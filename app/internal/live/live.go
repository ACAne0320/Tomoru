package live

import (
	"context"
	"encoding/base64"
	"errors"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"tomoru/internal/asr"
	"tomoru/internal/engine"
	"tomoru/internal/lang"
	"tomoru/internal/segment"
	"tomoru/internal/translate"
	"tomoru/internal/usage"
)

type Line struct {
	ID             int
	Speaker        int
	Src            string
	BeforeGlossary string
	Lang           string
	AsSaid         bool
	Tgt            string
	Outcome        Outcome
	Err            error
	Draft          string
	Start, End     time.Time
}

type Outcome int

const (
	Translating Outcome = iota
	Translated
	Untranslated
	Failed
	Skipped
	Canceled
)

func (l Line) Done() bool { return l.Outcome != Translating }

var ErrBehind = errors.New("behind")

type Phase string

const (
	PhaseStarting    Phase = "starting"
	PhaseDownloading Phase = "downloading"
	PhaseLoading     Phase = "loading"
	PhaseListening   Phase = "listening"
	PhaseStopped     Phase = "stopped"
)

type State struct {
	Phase          Phase
	Lines          []Line
	Pending        string
	PendingPreview string
	PendingLang    string
	Draft          string
	Voice          bool
	ManyVoices     bool
	Slow           bool
	Err            error
	Stats          Stats
	StatsAt        time.Time
	SpeechEnd      time.Time
}

func (s State) PendingText() string { return s.Pending + s.PendingPreview }

type Stats = usage.Counts

const MaxLines = 10

type Config struct {
	Context                 context.Context
	Now                     func() time.Time
	OnLine                  func(LineEvent)
	LineMetadata            func() any
	Engine                  string
	Recognize               asr.Factory
	Speakers                func() Speakers
	CommitVolatileSentences bool
	FinalsEndUtterances     bool
	FinalsCorrect           bool
	Finalizer               func(engine.Event) (through float64, ok bool)
	Src, Tgt                string
	App                     string
	File                    string
	Translator              translate.Translator
	Parallel                int
	Draft                   bool
	Terms                   func(text string) (string, []translate.Term)
	About                   func() string
}

type Speakers interface {
	Observe(pcm []byte, at int64)
	SpeakerIn(from, to int64) int
	Stop()
}

type stopper interface {
	Stop()
	Abort()
	Done() <-chan struct{}
	Err() error
}

type Session struct {
	cfg      Config
	speakers Speakers
	onChange func(State)
	seg      *segment.Segmenter
	proc     finalizer
	procs    []stopper
	queue    chan queued
	again    chan queued
	ctx      context.Context
	cancel   context.CancelFunc

	eventMu       sync.Mutex
	procMu        sync.Mutex
	mu            sync.Mutex
	state         State
	next          int
	active        map[int]activeLine
	stopped       bool
	finishing     atomic.Bool
	workers       sync.WaitGroup
	notifications []notification
	wake          chan struct{}
	reportsDone   chan struct{}
	workersDone   chan struct{}
	started       chan struct{}
	reportsClosed bool

	draft drafter

	errMu   sync.Mutex
	lastErr string

	voiceAt    float64
	voiceOn    bool
	firstVoice int

	clockT              float64
	clockAt             time.Time
	heardAt             time.Time
	voiceStart, saidEnd time.Time
	heard, heardFinal   string
	unconfirmed         engine.Event
	billed              interface{ Sent() float64 }
	ends                map[int]endPair
}

const (
	draftEvery       = 250 * time.Millisecond
	serialDraftEvery = time.Second
)

type drafter struct {
	gen           int
	running       bool
	letters       int
	reqText       string
	reqLang       string
	shownText     string
	shownLang     string
	completed     string
	completedText string
	completedLang string
	at            time.Time
	cancel        context.CancelFunc
}

func (d *drafter) commit() {
	d.gen++
	d.letters = 0
	d.reqText, d.reqLang = "", ""
	d.shownText, d.shownLang = "", ""
	d.completed, d.completedText, d.completedLang = "", "", ""
	d.at = time.Time{}
	if d.cancel != nil {
		d.cancel()
	}
	d.running, d.cancel = false, nil
}

func (d *drafter) cancelReq() {
	d.gen++
	if d.cancel != nil {
		d.cancel()
	}
	d.running, d.cancel = false, nil
	d.reqText, d.reqLang = "", ""
}

func (d *drafter) due(letters, step int, every time.Duration, now time.Time) bool {
	return !d.running && letters-d.letters >= step && now.Sub(d.at) >= every
}

func (d *drafter) start(letters int, text, src string, now time.Time, cancel context.CancelFunc) int {
	d.running, d.letters, d.reqText, d.reqLang, d.at, d.cancel = true, letters, text, src, now, cancel
	return d.gen
}

func (d *drafter) finish(gen int) bool {
	if gen != d.gen {
		return false
	}
	d.running, d.cancel = false, nil
	d.reqText, d.reqLang = "", ""
	return true
}

func draftNorm(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

func draftCompatible(draftText, draftLang, curText, curLang string) bool {
	if draftLang != curLang {
		return false
	}
	a, b := draftNorm(draftText), draftNorm(curText)
	return a != "" && strings.HasPrefix(b, a)
}

func draftCarries(draftText, draftLang, line, lineLang string) bool {
	if draftCompatible(draftText, draftLang, line, lineLang) {
		return true
	}
	if draftLang != lineLang {
		return false
	}
	a, b := draftNorm(draftText), draftNorm(line)
	return b != "" && strings.HasPrefix(a, b) && 2*utf8.RuneCountInString(b) >= utf8.RuneCountInString(a)
}

func draftSource(text, src string) string {
	if lang.Spaced(src) {
		if i := strings.LastIndexByte(text, ' '); i > 0 && !strings.HasSuffix(text, " ") {
			return text[:i]
		}
	}
	return text
}

type endPair struct{ spoke, shown time.Time }

const maxEnds = 64

func (s *Session) pairEndLocked(st *State, seq int, spoke, shown time.Time) {
	p, ok := s.ends[seq]
	if !ok {
		return
	}
	if !spoke.IsZero() {
		p.spoke = spoke
	}
	if !shown.IsZero() {
		p.shown = shown
	}
	if p.spoke.IsZero() || p.shown.IsZero() {
		s.ends[seq] = p
		return
	}
	delete(s.ends, seq)
	st.Stats.Latency.EndToEnd.Add(p.shown.Sub(p.spoke))
}

func (s *Session) waitEndLocked(seq int) {
	s.ends[seq] = endPair{}
	for len(s.ends) > maxEnds {
		oldest := seq
		for k := range s.ends {
			oldest = min(oldest, k)
		}
		delete(s.ends, oldest)
	}
}

type queued struct {
	Line
	seq      int
	at       time.Time
	dialogue bool
	again    bool
}

func (s *Session) wall(t float64) time.Time {
	if s.clockAt.IsZero() {
		return time.Time{}
	}
	return s.clockAt.Add(time.Duration((t - s.clockT) * float64(time.Second)))
}

func since(t time.Time) (time.Duration, bool) {
	if t.IsZero() {
		return 0, false
	}
	return time.Since(t), true
}

const firstTextWait = 10 * time.Second

type finalizer interface{ Finalize(t float64) error }

func Start(cfg Config, onChange func(State)) (session *Session, err error) {
	s := newStartingSession(cfg, onChange)
	defer func() {
		close(s.started)
		if err != nil {
			s.stop(err)
			s.wait()
		}
	}()
	if err := s.ctx.Err(); err != nil {
		return nil, err
	}
	locale := lang.Locale(cfg.Src)
	if cfg.Recognize == nil {
		p, err := engine.Listen(cfg.Engine, engine.ListenOptions{Locale: locale, App: cfg.App, File: cfg.File}, s.handle)
		if err != nil {
			return nil, err
		}
		s.installProcesses(p, p)
	} else {
		rec, err := cfg.Recognize(cfg.Src, s.handle)
		if err != nil {
			return nil, err
		}
		s.installProcesses(nil, rec)
		hear, err := engine.Listen(cfg.Engine, engine.ListenOptions{Locale: locale, App: cfg.App, File: cfg.File, NoRecognition: true}, func(ev engine.Event) {
			switch ev.Type {
			case engine.EventAudio:
				rec.Audio(ev)
				if s.speakers != nil {
					if pcm, err := base64.StdEncoding.DecodeString(ev.PCM); err == nil {
						s.speakers.Observe(pcm, int64(ev.T*16000))
					}
				}
			case engine.EventVoice:
				if v, ok := rec.(asr.VoiceHearer); ok {
					v.Voice(ev)
				}
			default:
				s.handle(ev)
			}
		})
		if err != nil {
			return nil, err
		}
		s.installProcesses(nil, hear)
		s.procMu.Lock()
		s.billed, _ = rec.(interface{ Sent() float64 })
		s.procMu.Unlock()
	}
	var once sync.Once
	for _, p := range s.processes() {
		go func() {
			<-p.Done()
			if s.finishing.Load() {
				return
			}
			once.Do(func() {
				s.stop(p.Err())
			})
		}()
	}
	return s, nil
}

func volatileParts(ev engine.Event) []segment.Token {
	parts := make([]segment.Token, len(ev.Tokens))
	at := ev.Start
	for i, t := range ev.Tokens {
		if t.Start != nil {
			at = *t.Start
		}
		parts[i] = segment.Token{Text: t.Text, Start: at}
	}
	return parts
}

func newStartingSession(cfg Config, onChange func(State)) *Session {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	s := &Session{
		cfg:         cfg,
		onChange:    onChange,
		seg:         segment.New(segment.Config{CommitVolatileSentences: cfg.CommitVolatileSentences, FinalsEndUtterances: cfg.FinalsEndUtterances, FinalsCorrect: cfg.FinalsCorrect}),
		queue:       make(chan queued, 64),
		again:       make(chan queued, 64),
		ends:        map[int]endPair{},
		state:       State{Phase: PhaseStarting},
		active:      make(map[int]activeLine),
		wake:        make(chan struct{}, 1),
		reportsDone: make(chan struct{}),
		workersDone: make(chan struct{}),
		started:     make(chan struct{}),
	}
	parent := cfg.Context
	if parent == nil {
		parent = context.Background()
	}
	s.ctx, s.cancel = context.WithCancel(parent)
	if cfg.Speakers != nil {
		s.speakers = cfg.Speakers()
	}
	s.ctx = translate.WithUsage(s.ctx, func(u translate.Usage) {
		s.update(func(st *State) {
			st.Stats.InTokens, st.Stats.OutTokens = st.Stats.InTokens+u.In, st.Stats.OutTokens+u.Out
		})
	})
	s.mu.Lock()
	if cfg.Translator != nil {
		for range max(1, cfg.Parallel) {
			s.spawnLocked(s.translateLoop)
		}
	}
	s.warmLocked()
	s.mu.Unlock()
	go s.reportLoop()
	go func() {
		<-s.ctx.Done()
		s.stop(parent.Err())
		<-s.started
		s.workers.Wait()
		close(s.workersDone)
		s.mu.Lock()
		s.reportsClosed = true
		s.signalReports()
		s.mu.Unlock()
	}()
	return s
}

func (s *Session) handle(ev engine.Event) {
	s.eventMu.Lock()
	defer s.eventMu.Unlock()
	if s.ctx.Err() != nil || s.finishing.Load() {
		return
	}
	if s.cfg.Finalizer != nil {
		if through, ok := s.cfg.Finalizer(ev); ok {
			s.procMu.Lock()
			proc := s.proc
			s.procMu.Unlock()
			if proc != nil {
				proc.Finalize(through)
			}
		}
	}
	var acts []segment.Action
	var lat usage.Latency
	switch ev.Type {
	case engine.EventState:
		s.update(func(st *State) { st.Phase = Phase(ev.State) })
		return
	case engine.EventSlow:
		s.update(func(st *State) { st.Slow = ev.On })
		return
	case engine.EventClock:
		s.clockT, s.clockAt = ev.T, s.cfg.Now()
		acts = s.seg.Tick(ev.T)
	case engine.EventVoice:
		acts = s.seg.Voice(ev.On, ev.T)
		spoke := 0.0
		if s.voiceOn && !ev.On {
			spoke = max(0, ev.T-s.voiceAt)
		}
		began := ev.On && !s.voiceOn
		if began {
			s.voiceAt, s.heardAt = ev.T, s.wall(ev.T)
			s.voiceStart = s.heardAt
			if s.voiceStart.IsZero() {
				s.voiceStart = s.cfg.Now()
			}
		}
		s.voiceOn = ev.On
		var speechEnd time.Time
		if spoke > 0 {
			speechEnd = s.wall(ev.T)
			if speechEnd.IsZero() {
				speechEnd = s.cfg.Now()
			}
		}
		s.update(func(st *State) {
			if began {
				s.warmLocked()
			}
			st.Voice, st.Stats.SpeechSeconds = ev.On, st.Stats.SpeechSeconds+spoke
			if spoke > 0 {
				st.SpeechEnd = speechEnd
			}
		})
	case engine.EventResult:
		s.noteHeard(ev)
		if d, ok := since(s.heardAt); ok && (strings.TrimSpace(ev.Text()) != "" || strings.TrimSpace(ev.Preview) != "") {
			if d <= firstTextWait {
				lat.FirstText.Add(d)
			}
			s.heardAt = time.Time{}
		}
		if ev.Final {
			s.unconfirmed = engine.Event{}
			var toks []segment.Token
			for _, t := range ev.Tokens {
				if t.Start != nil && t.End != nil {
					toks = append(toks, segment.Token{Text: t.Text, Start: *t.Start, End: *t.End, Speaker: ev.Speaker})
				}
			}
			if n := len(toks); n > 0 {
				if d, ok := since(s.wall(toks[n-1].End)); ok {
					lat.Final.Add(d)
				}
			}
			acts = s.seg.Final(toks)
		} else {
			s.unconfirmed = ev
			acts = s.seg.Volatile(volatileParts(ev), ev.End, ev.Speaker)
		}
	case engine.EventHungUp:
		s.commit(append(s.confirmPreview(), s.seg.Flush()...), lat)
		acts = s.seg.Final(nil)
	default:
		return
	}
	s.commit(acts, lat)
}

func (s *Session) commit(acts []segment.Action, lat usage.Latency) {
	var added []queued
	var segs []*segment.Segment
	type ended struct {
		seq int
		at  time.Time
	}
	var spoke []ended
	now := time.Now()
	heard := s.spoken(s.heard)
	for _, a := range acts {
		l := heard
		if a.Commit.Final {
			l = s.spoken(s.heardFinal)
		}
		spk := a.Commit.Speaker
		if spk == 0 && s.speakers != nil {
			spk = s.speakers.SpeakerIn(int64(a.Commit.Start*16000), int64(a.Commit.End*16000))
		}
		q := queued{Line: Line{Src: a.Commit.Text, Lang: l, Speaker: spk}, seq: a.Commit.Seq, at: now}
		if src, _ := s.terms(q.Src); src != q.Src {
			q.Src, q.BeforeGlossary = src, q.Src
		}
		if a.Commit.Final {
			spoke = append(spoke, ended{q.seq, s.wall(a.Commit.End)})
		}
		added, segs = append(added, q), append(segs, a.Commit)
	}
	s.said(added, segs, s.cfg.Now())
	for _, e := range s.seg.Ended() {
		spoke = append(spoke, ended{e.Seq, s.wall(e.End)})
	}
	settled := s.seg.Settled()
	pending, _ := s.terms(s.seg.Pending())
	preview := s.cleanPreview(pending, s.unconfirmed.Preview)
	var sent float64
	s.procMu.Lock()
	billed := s.billed
	s.procMu.Unlock()
	if billed != nil {
		sent = billed.Sent()
	}
	s.update(func(st *State) {
		st.Stats.Latency.FirstText.Merge(lat.FirstText)
		st.Stats.Latency.Final.Merge(lat.Final)
		st.Stats.AudioSeconds = max(st.Stats.AudioSeconds, sent)
		for _, c := range settled {
			s.settleLocked(st, c.Seq, c.Text)
		}
		for i, q := range added {
			s.next++
			q.ID = s.next
			if st.Draft != "" && draftCarries(s.draft.shownText, s.draft.shownLang, q.Src, q.Lang) {
				q.Draft = st.Draft
			}
			st.Draft = ""
			s.draft.commit()
			var metadata any
			if s.cfg.LineMetadata != nil {
				metadata = s.cfg.LineMetadata()
			}
			switch {
			case q.Speaker == 0:
			case s.firstVoice == 0:
				s.firstVoice = q.Speaker
			case q.Speaker != s.firstVoice:
				st.ManyVoices = true
			}
			q.dialogue = st.ManyVoices
			x := activeLine{Line: q.Line, metadata: metadata, seq: q.seq, dialogue: q.dialogue, unsettled: segs[i].Unsettled}
			s.active[q.ID] = x
			s.emitLineLocked(LineCommitted, q.Line, metadata)
			st.Lines = append(st.Lines, q.Line)
			st.Stats.Lines++
			if s.cfg.Translator == nil || q.Lang == s.cfg.Tgt {
				x.Outcome, x.AsSaid = Untranslated, s.cfg.Translator != nil
				s.endLineLocked(st, x)
			} else if s.enqueueLocked(&x, q) {
				s.waitEndLocked(q.seq)
			} else {
				x.Outcome, x.Err = Skipped, ErrBehind
				s.endLineLocked(st, x)
			}
		}
		for _, e := range spoke {
			if !e.at.IsZero() {
				s.pairEndLocked(st, e.seq, e.at, time.Time{})
			}
		}
		if n := len(st.Lines); n > MaxLines {
			st.Lines = st.Lines[n-MaxLines:]
		}
		st.Pending, st.PendingPreview, st.PendingLang = pending, preview, heard
		s.maybeDraftLocked(st)
	})
}

func (s *Session) confirmPreview() []segment.Action {
	ev := s.unconfirmed
	if ev.Preview == "" {
		return nil
	}
	s.unconfirmed = engine.Event{}
	whole := segment.Token{Text: ev.Text() + ev.Preview, Start: ev.Start}
	return s.seg.Volatile([]segment.Token{whole}, ev.End, ev.Speaker)
}

func (s *Session) cleanPreview(pending, raw string) string {
	if raw == "" {
		return ""
	}
	lead := pending != "" && strings.HasPrefix(raw, " ")
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	trimmed, _ = s.terms(trimmed)
	if lead && !strings.HasPrefix(trimmed, " ") {
		return " " + trimmed
	}
	return trimmed
}

func (s *Session) noteHeard(ev engine.Event) {
	if ev.Lang == "" && strings.TrimSpace(ev.Text()) == "" && strings.TrimSpace(ev.Preview) == "" {
		return
	}
	s.heard = ev.Lang
	if ev.Final {
		s.heardFinal = ev.Lang
	}
}

func (s *Session) said(lines []queued, segs []*segment.Segment, now time.Time) {
	var untimed []int
	total := 0
	for i, seg := range segs {
		start, end := s.wall(seg.Start), s.wall(seg.End)
		if !seg.Final || start.IsZero() || start.After(end) {
			untimed = append(untimed, i)
			total += max(1, utf8.RuneCountInString(seg.Text))
			continue
		}
		lines[i].Start, lines[i].End = start, end
		s.saidEnd = end
	}
	if len(untimed) == 0 {
		return
	}
	start := s.voiceStart
	if start.Before(s.saidEnd) {
		start = s.saidEnd
	}
	if start.IsZero() || start.After(now) {
		start = now
	}
	span, done := now.Sub(start), 0
	for _, i := range untimed {
		lines[i].Start = start.Add(span * time.Duration(done) / time.Duration(total))
		done += max(1, utf8.RuneCountInString(segs[i].Text))
		lines[i].End = start.Add(span * time.Duration(done) / time.Duration(total))
	}
	s.saidEnd = now
}

func (s *Session) spoken(heard string) string {
	if heard != "" || s.cfg.Src == lang.Auto {
		return heard
	}
	return s.cfg.Src
}

func draftStep(code string, serial bool) int {
	if serial {
		switch {
		case lang.Chinese(code):
			return 4
		case code == "ja", code == "ko":
			return 5
		}
		return 10
	}
	switch {
	case lang.Chinese(code):
		return 2
	case code == "ja", code == "ko":
		return 3
	}
	return 6
}

type serialTranslator interface {
	Serial() bool
}

func (s *Session) maybeDraftLocked(st *State) {
	if !s.cfg.Draft || s.cfg.Translator == nil || s.ctx.Err() != nil {
		return
	}
	pending := st.PendingText()
	src := st.PendingLang
	n := segment.Letters(pending)
	if n == 0 || src == s.cfg.Tgt {
		if st.Draft != "" || s.draft.running {
			s.draft.commit()
		}
		st.Draft, s.draft.letters = "", 0
		return
	}
	if s.draft.running && !draftCompatible(s.draft.reqText, s.draft.reqLang, pending, src) {
		s.draft.cancelReq()
	}
	if s.draft.completed != "" && !draftCompatible(s.draft.completedText, s.draft.completedLang, pending, src) {
		s.draft.completed, s.draft.completedText, s.draft.completedLang = "", "", ""
	}
	if st.Draft != "" && !draftCompatible(s.draft.shownText, s.draft.shownLang, pending, src) {
		if s.draft.completed != "" {
			st.Draft = s.draft.completed
			s.draft.shownText, s.draft.shownLang = s.draft.completedText, s.draft.completedLang
			s.draft.letters = segment.Letters(s.draft.completedText)
		} else {
			st.Draft = ""
			s.draft.shownText, s.draft.shownLang = "", ""
			s.draft.letters = 0
			s.draft.at = time.Time{}
		}
	}
	if !s.draft.running && s.draft.completed == "" && st.Draft == "" && s.draft.letters > 0 {
		s.draft.letters = 0
		s.draft.at = time.Time{}
	}
	serial := false
	if tr, ok := s.cfg.Translator.(serialTranslator); ok && tr.Serial() {
		serial = true
		if s.translatingLocked() {
			return
		}
	}
	every := draftEvery
	if serial {
		every = serialDraftEvery
	}
	if !s.draft.due(n, draftStep(src, serial), every, time.Now()) {
		return
	}
	text, dialogue := draftSource(pending, src), st.ManyVoices
	if segment.Letters(text) == 0 {
		return
	}
	_, terms := s.terms(text)
	ctx, cancel := context.WithCancel(s.ctx)
	gen := s.draft.start(n, text, src, time.Now(), cancel)
	s.spawnLocked(func() {
		defer cancel()
		out, err := s.cfg.Translator.Translate(ctx, translate.Request{Src: src, Tgt: s.cfg.Tgt, Text: text, Draft: true, Terms: terms, About: s.about(), Dialogue: dialogue}, func(partial string) {
			draft := strings.TrimSpace(partial)
			if draft == "" {
				return
			}
			s.update(func(st *State) {
				if s.draft.gen != gen || !draftCompatible(text, src, st.PendingText(), st.PendingLang) {
					return
				}
				if st.Draft == "" || utf8.RuneCountInString(draft) >= utf8.RuneCountInString(st.Draft) {
					st.Draft = draft
					s.draft.shownText, s.draft.shownLang = text, src
				}
			})
		})
		s.update(func(st *State) {
			if !s.draft.finish(gen) {
				return
			}
			curPending, curLang := st.PendingText(), st.PendingLang
			if err != nil || out == "" {
				if s.draft.completed != "" && draftCompatible(s.draft.completedText, s.draft.completedLang, curPending, curLang) {
					st.Draft = s.draft.completed
					s.draft.shownText, s.draft.shownLang = s.draft.completedText, s.draft.completedLang
				} else {
					st.Draft = ""
					s.draft.shownText, s.draft.shownLang = "", ""
					s.draft.completed, s.draft.completedText, s.draft.completedLang = "", "", ""
				}
				return
			}
			if !draftCompatible(text, src, curPending, curLang) {
				s.maybeDraftLocked(st)
				return
			}
			s.draft.completed, s.draft.completedText, s.draft.completedLang = out, text, src
			s.draft.shownText, s.draft.shownLang = text, src
			st.Draft = out
			s.maybeDraftLocked(st)
		})
	})
}

func (s *Session) translateLoop() {
	for {
		l, ok := s.nextQueued()
		if !ok {
			return
		}
		if !l.again {
			s.update(func(st *State) { st.Stats.Latency.Queue.Add(time.Since(l.at)) })
		}
		s.translate(l)
		if s.finishing.Load() {
			s.stopWhenDone()
		}
	}
}

func (s *Session) nextQueued() (l queued, ok bool) {
	select {
	case l = <-s.queue:
		return l, s.ctx.Err() == nil
	default:
	}
	select {
	case <-s.ctx.Done():
	case l = <-s.queue:
	case l = <-s.again:
	}
	return l, s.ctx.Err() == nil
}

func (s *Session) translate(l queued) {
	s.mu.Lock()
	asked, ok := s.active[l.ID]
	s.mu.Unlock()
	if !ok {
		return
	}
	_, terms := s.terms(asked.Src)
	r := translate.Request{Src: asked.Lang, Tgt: s.cfg.Tgt, Text: asked.Src, Terms: terms, About: s.about(), Dialogue: l.dialogue}
	shown, replaces := l.again, asked.Outcome == Translated
	first := func(st *State) {
		if shown {
			return
		}
		shown = true
		st.Stats.Latency.FirstTranslation.Add(time.Since(l.at))
		s.pairEndLocked(st, l.seq, time.Time{}, time.Now())
	}
	out, err := s.cfg.Translator.Translate(s.ctx, r, func(partial string) {
		tgt := strings.TrimSpace(partial)
		if replaces {
			return
		}
		s.update(func(st *State) {
			if tgt != "" {
				first(st)
			}
			x, ok := s.active[l.ID]
			if !ok || x.Tgt == tgt {
				return
			}
			x.Tgt, x.Outcome, x.Err = tgt, Translating, nil
			s.active[l.ID] = x
			lineOf(st, l.ID, func(line *Line) { *line = x.Line })
			s.emitLineLocked(LineProgress, x.Line, x.metadata)
		})
	})
	s.update(func(st *State) {
		x, ok := s.active[l.ID]
		if !ok {
			return
		}
		if err == nil {
			x.Outcome, x.Tgt, x.Err = Translated, out, nil
			first(st)
			if !l.again {
				st.Stats.Latency.Translation.Add(time.Since(l.at))
				st.Stats.Chars += utf8.RuneCountInString(strings.Join(strings.Fields(out), ""))
			}
		}
		if !shown {
			delete(s.ends, l.seq)
		}
		if !sameWords(asked.Src, x.Src, x.Lang) &&
			s.enqueueLocked(&x, queued{Line: x.Line, seq: x.seq, at: time.Now(), dialogue: x.dialogue, again: true}) {
			s.keepLineLocked(st, x)
			return
		}
		if err != nil && !replaces {
			x.Outcome, x.Err = Failed, err
			if s.ctx.Err() == nil {
				st.Stats.Failed++
			}
		}
		x.translating = false
		s.endLineLocked(st, x)
		if !s.translatingLocked() {
			s.maybeDraftLocked(st)
		}
	})
	s.logErr(err)
}

func (s *Session) logErr(err error) {
	if s.ctx.Err() != nil {
		return
	}
	s.errMu.Lock()
	defer s.errMu.Unlock()
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	if msg != "" && msg != s.lastErr {
		log.Printf("translate: %s", msg)
	}
	s.lastErr = msg
}

func (s *Session) warmLocked() {
	if w, ok := s.cfg.Translator.(interface{ Warm(context.Context) }); ok {
		s.spawnLocked(func() { w.Warm(s.ctx) })
	}
}

func (s *Session) spawnLocked(f func()) {
	if s.stopped || s.ctx.Err() != nil {
		return
	}
	s.workers.Add(1)
	go func() {
		defer s.workers.Done()
		f()
	}()
}

func (s *Session) about() string {
	if s.cfg.About == nil {
		return ""
	}
	return s.cfg.About()
}

func (s *Session) terms(text string) (string, []translate.Term) {
	if s.cfg.Terms == nil || text == "" {
		return text, nil
	}
	return s.cfg.Terms(text)
}

func lineOf(st *State, id int, f func(*Line)) {
	for i := range st.Lines {
		if st.Lines[i].ID == id {
			f(&st.Lines[i])
		}
	}
}

func (s *Session) update(f func(*State)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || s.ctx.Err() != nil {
		return
	}
	f(&s.state)
	s.emitStateLocked()
}
