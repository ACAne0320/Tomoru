package segment

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/width"
)

type Token struct {
	Text       string
	Start, End float64
	Speaker    int
}

type Segment struct {
	Text       string
	Final      bool
	Start, End float64
	Reason     Reason
	Seq        int
	Speaker    int
	Unsettled  bool
}

type Reason string

const (
	Sentence    Reason = "sentence"
	Pause       Reason = "pause"
	Length      Reason = "length"
	SpeakerTurn Reason = "speaker"
)

type Ended struct {
	Seq int
	End float64
}

type Settled struct {
	Seq  int
	Text string
}

type Action struct {
	Commit *Segment
}

type Config struct {
	CommitVolatileSentences bool
	FinalsEndUtterances     bool
	FinalsCorrect           bool
	TailWait                float64
	MaxWidth                int
}

type Segmenter struct {
	cfg            Config
	stable         []Token
	committedUntil float64
	vol            string
	volParts       []Token
	volEnd         float64
	volCommitted   string
	volSegs        []volSeg
	ended          []Ended
	settled        []Settled
	seq            int
	lastSpeechEnd  float64
	clock          float64

	voiceKnown bool
	voiceOn    bool
	offAt      float64

	spk    int
	volSpk int
}

type volSeg struct{ seq, end int }

func (s *Segmenter) Ended() []Ended {
	e := s.ended
	s.ended = nil
	return e
}

func (s *Segmenter) Settled() []Settled {
	out := s.settled
	s.settled = nil
	return out
}

func New(cfg Config) *Segmenter {
	if cfg.TailWait == 0 {
		cfg.TailWait = 0.6
	}
	if cfg.MaxWidth == 0 {
		cfg.MaxWidth = 90
	}
	return &Segmenter{cfg: cfg}
}

func (s *Segmenter) Final(incoming []Token) []Action {
	var acts []Action
	var toks []Token
	for _, t := range incoming {
		if t.Start >= s.committedUntil-0.005 && t.Text != "" {
			toks = append(toks, t)
		}
	}
	switch {
	case s.volCommitted == "":
	case s.cfg.FinalsCorrect:
		toks = s.correct(toks)
	case len(toks) > 0:
		toks = s.reconcile(toks)
	}
	if len(toks) > 0 {
		if spk := toks[0].Speaker; s.spk > 0 && spk != s.spk {
			if seg := s.flush(SpeakerTurn); seg != nil {
				acts = append(acts, Action{Commit: seg})
			}
		}
		s.spk = toks[0].Speaker
	}
	s.stable = append(s.stable, toks...)
	s.vol, s.volParts = "", nil
	if len(incoming) > 0 {
		s.volEnd = max(s.volEnd, incoming[len(incoming)-1].End)
	}
	for i := len(incoming) - 1; i >= 0; i-- {
		if hasSpeech(incoming[i].Text) {
			s.lastSpeechEnd = max(s.lastSpeechEnd, incoming[i].End)
			break
		}
	}
	s.clock = max(s.clock, s.volEnd)
	return append(acts, s.evaluate()...)
}

func (s *Segmenter) flush(reason Reason) *Segment {
	text := clean(s.stableText())
	st := s.stable
	s.stable, s.vol, s.volParts, s.volCommitted, s.volSegs = nil, "", nil, "", nil
	if !hasSpeech(text) {
		return nil
	}
	seg := &Segment{Text: text, Final: true, Reason: reason, Speaker: s.spk, Start: st[0].Start, End: st[len(st)-1].End}
	s.committedUntil = max(s.committedUntil, seg.End)
	s.seq++
	seg.Seq = s.seq
	return seg
}

func (s *Segmenter) reconcile(toks []Token) []Token {
	finalText := joinTokens(toks)
	if !hasSpeech(finalText) {
		return s.finalsWithoutSpeech(toks)
	}
	s.dropRevised(finalText)
	if s.volCommitted == "" {
		return toks
	}
	s.timeVolSegs(toks, finalText)
	switch {
	case len(norm(finalText)) < len(norm(s.volCommitted)):
		return s.finalsInsideCommitted(toks, finalText)
	}
	return s.finalsPastCommitted(toks, finalText)
}

func (s *Segmenter) correct(toks []Token) []Token {
	finalText := joinTokens(toks)
	if !hasSpeech(finalText) {
		s.settle(s.volSegs)
		s.volCommitted, s.volSegs = "", nil
		return nil
	}
	pending := s.volPending()
	allCommitted := !hasSpeech(pending)
	s.dropRevised(finalText)
	from := 0
	for i, end := range s.partEnds(pending, finalText) {
		v := s.volSegs[i]
		to := max(from, boundary(toks, tokenCount(toks, end)))
		if allCommitted && i == len(s.volSegs)-1 {
			to = len(toks)
		}
		text := clean(joinTokens(toks[from:to]))
		if !hasSpeech(text) {
			text = ""
		}
		s.settled = append(s.settled, Settled{Seq: v.seq, Text: text})
		if to > 0 {
			s.ended = append(s.ended, Ended{Seq: v.seq, End: toks[to-1].End})
			s.committedUntil = toks[to-1].End
		}
		from = to
	}
	s.volCommitted, s.volSegs = "", nil
	return toks[from:]
}

func (s *Segmenter) partEnds(pending, finalText string) []int {
	committed := []rune(s.volCommitted)
	letters := make([]int, len(s.volSegs))
	for i, v := range s.volSegs {
		letters[i] = len(norm(string(committed[:min(v.end, len(committed))])))
	}
	return alignEnds(s.volCommitted+pending, letters, finalText)
}

const boundaryReach = 8

func boundary(toks []Token, k int) int {
	near := func(fits func(int) bool) (int, bool) {
		if fits(k) {
			return k, true
		}
		back, ahead := 0, 0
		for d := 1; d <= len(toks); d++ {
			if k+d <= len(toks) {
				ahead += Letters(toks[k+d-1].Text)
				if ahead <= boundaryReach && fits(k+d) {
					return k + d, true
				}
			}
			if k-d > 0 {
				back += Letters(toks[k-d].Text)
				if back <= boundaryReach && fits(k-d) {
					return k - d, true
				}
			}
		}
		return k, false
	}
	if at, ok := near(func(i int) bool {
		text := []rune(strings.TrimSpace(joinTokens(toks[:i])))
		return len(text) > 0 && (isEnder(text[len(text)-1]) || isCloser(text[len(text)-1]))
	}); ok {
		return at
	}
	if !strings.Contains(strings.TrimSpace(joinTokens(toks)), " ") {
		return k
	}
	at, _ := near(func(i int) bool {
		return i == len(toks) || i > 0 && (strings.HasPrefix(toks[i].Text, " ") || strings.HasSuffix(toks[i-1].Text, " "))
	})
	return at
}

func (s *Segmenter) settle(segs []volSeg) {
	if !s.cfg.FinalsCorrect {
		return
	}
	for _, v := range segs {
		s.settled = append(s.settled, Settled{Seq: v.seq})
	}
}

func (s *Segmenter) dropRevised(finalText string) {
	for !agrees(s.volCommitted, finalText) {
		if len(s.volSegs) == 0 {
			s.volCommitted = ""
			return
		}
		cut := min(s.volSegs[0].end, len([]rune(s.volCommitted)))
		s.volCommitted = string([]rune(s.volCommitted)[cut:])
		s.settle(s.volSegs[:1])
		s.volSegs = s.volSegs[1:]
		for i := range s.volSegs {
			s.volSegs[i].end -= cut
		}
	}
}

func agrees(a, b string) bool {
	if len(norm(b)) < len(norm(a)) {
		a, b = b, a
	}
	n := len(norm(a))
	_, cost := align(a, b)
	return 4*(n-cost) >= n
}

func (s *Segmenter) finalsWithoutSpeech(toks []Token) []Token {
	s.committedUntil = toks[len(toks)-1].End
	s.volCommitted, s.volSegs = "", nil
	return nil
}

func (s *Segmenter) finalsInsideCommitted(toks []Token, finalText string) []Token {
	d := alignEnd(finalText, s.volCommitted)
	s.volCommitted = string([]rune(s.volCommitted)[d:])
	for i := range s.volSegs {
		s.volSegs[i].end = max(0, s.volSegs[i].end-d)
	}
	s.committedUntil = toks[len(toks)-1].End
	return nil
}

func (s *Segmenter) finalsPastCommitted(toks []Token, finalText string) []Token {
	k := tokenCount(toks, alignEnd(s.volCommitted, finalText))
	if k > 0 {
		s.committedUntil = toks[k-1].End
	}
	s.volCommitted, s.volSegs = "", nil
	return toks[k:]
}

func (s *Segmenter) timeVolSegs(toks []Token, finalText string) {
	vc := []rune(s.volCommitted)
	covered := len(norm(finalText))
	keep := s.volSegs[:0]
	for _, v := range s.volSegs {
		upTo := string(vc[:min(v.end, len(vc))])
		if len(norm(upTo)) > covered {
			keep = append(keep, v)
			continue
		}
		if k := tokenCount(toks, alignEnd(upTo, finalText)); k > 0 {
			s.ended = append(s.ended, Ended{Seq: v.seq, End: toks[k-1].End})
		}
	}
	s.volSegs = keep
}

func (s *Segmenter) Volatile(parts []Token, end float64, speaker int) []Action {
	var acts []Action
	if s.spk > 0 && speaker != s.spk {
		if len(s.stable) > 0 {
			if seg := s.flush(SpeakerTurn); seg != nil {
				acts = append(acts, Action{Commit: seg})
			}
		}
		s.spk = speaker
	}
	s.clock = max(s.clock, end)
	s.vol, s.volParts, s.volEnd = joinTokens(parts), parts, end
	s.volSpk = speaker
	if hasSpeech(s.vol) {
		s.lastSpeechEnd = max(s.lastSpeechEnd, end)
	}
	return append(acts, s.evaluate()...)
}

func (s *Segmenter) volTimeAt(at int) float64 {
	n := 0
	for i, p := range s.volParts {
		r := []rune(p.Text)
		if at >= n+len(r) && i < len(s.volParts)-1 {
			n += len(r)
			continue
		}
		end := s.volEnd
		if i+1 < len(s.volParts) {
			end = s.volParts[i+1].Start
		}
		total := Letters(p.Text)
		if total == 0 || end <= p.Start {
			return p.Start
		}
		before := Letters(string(r[:min(len(r), max(0, at-n))]))
		return p.Start + (end-p.Start)*float64(before)/float64(total)
	}
	return s.volEnd
}

func (s *Segmenter) Voice(on bool, t float64) []Action {
	s.voiceKnown, s.voiceOn = true, on
	if !on {
		s.offAt = t
	}
	return s.evaluate()
}

func (s *Segmenter) Tick(clock float64) []Action {
	s.clock = max(s.clock, clock)
	return s.evaluate()
}

func (s *Segmenter) Flush() []Action {
	st := []rune(s.stableText())
	full := append(st, []rune(s.volPending())...)
	if seg := s.commit(full, len(st), len(full), Pause); seg != nil {
		return []Action{{Commit: seg}}
	}
	return nil
}

func (s *Segmenter) Pending() string { return clean(s.stableText() + s.volPending()) }

func (s *Segmenter) CommittedUntil() float64 { return s.committedUntil }

func (s *Segmenter) stableText() string { return joinTokens(s.stable) }

func (s *Segmenter) volPending() string { return string([]rune(s.vol)[s.volPendingAt():]) }

func (s *Segmenter) volPendingAt() int {
	if s.volCommitted == "" {
		return 0
	}
	return alignEnd(s.volCommitted, s.vol)
}

func (s *Segmenter) evaluate() []Action {
	var segs []*Segment
	segs = append(segs, s.commitSentences()...)
	if seg := s.commitTail(); seg != nil {
		segs = append(segs, seg)
	}
	segs = append(segs, s.cutLong()...)
	out := make([]Action, len(segs))
	for i, seg := range segs {
		out[i] = Action{Commit: seg}
	}
	return out
}

func (s *Segmenter) commitSentences() []*Segment {
	var out []*Segment
	for seg := s.commitFirstSentence(); seg != nil; seg = s.commitFirstSentence() {
		out = append(out, seg)
	}
	return out
}

func (s *Segmenter) commitTail() *Segment {
	if !hasSpeech(s.stableText()) || !s.cfg.FinalsEndUtterances && (hasSpeech(s.volPending()) || !s.quiet()) {
		return nil
	}
	st := []rune(s.stableText())
	return s.commit(st, len(st), len(st), Pause)
}

func (s *Segmenter) cutLong() []*Segment {
	var out []*Segment
	for s.tooLong(s.stableText() + s.volPending()) {
		seg := s.commitWithin()
		if seg == nil {
			break
		}
		out = append(out, seg)
	}
	return out
}

func (s *Segmenter) quiet() bool {
	if s.voiceKnown {
		return !s.voiceOn && s.clock-s.offAt >= s.cfg.TailWait
	}
	return s.clock-s.lastSpeechEnd >= s.cfg.TailWait
}

func (s *Segmenter) commitFirstSentence() *Segment {
	st := []rune(s.stableText())
	full := st
	if s.cfg.CommitVolatileSentences {
		full = append(st, []rune(s.volPending())...)
	}
	b := firstSentenceEnd(full)
	if b < 0 {
		return nil
	}
	if s.tooLong(string(full[:b])) {
		if seg := s.commitWithin(); seg != nil {
			return seg
		}
	}
	return s.commit(full, len(st), b, Sentence)
}

func (s *Segmenter) tooLong(text string) bool {
	return Width(clean(text)) > s.cfg.MaxWidth+s.cfg.MaxWidth/4
}

func (s *Segmenter) commitWithin() *Segment {
	st := []rune(s.stableText())
	full := append(st, []rune(s.volPending())...)
	fits := 0
	for fits < len(full) && Width(clean(string(full[:fits+1]))) <= s.cfg.MaxWidth {
		fits++
	}
	clause, word := -1, -1
	for i := 1; i < fits; i++ {
		if isClauseMark(full[i-1]) && len(norm(string(full[:i]))) >= 6 {
			clause = i
		}
		if unicode.IsSpace(full[i]) && isSpeech(full[i-1]) && len(norm(string(full[:i]))) >= 6 {
			word = i
		}
	}
	switch {
	case clause > 0 && Width(clean(string(full[:clause])))*3 >= s.cfg.MaxWidth:
		return s.commit(full, len(st), clause, Length)
	case word > 0:
		return s.commit(full, len(st), word, Length)
	case clause > 0:
		return s.commit(full, len(st), clause, Length)
	}
	return nil
}

func Width(text string) int {
	w := 0
	for _, r := range text {
		switch width.LookupRune(r).Kind() {
		case width.EastAsianWide, width.EastAsianFullwidth:
			w += 2
		default:
			w++
		}
	}
	return w
}

func (s *Segmenter) commit(full []rune, stableLen, cut int, reason Reason) *Segment {
	seg := &Segment{Reason: reason, Speaker: s.spk}
	if cut <= stableLen {
		k := tokenCount(s.stable, cut)
		if k == 0 {
			return nil
		}
		seg.Final, seg.Start, seg.End = true, s.stable[0].Start, s.stable[k-1].End
		s.committedUntil = seg.End
		s.stable = s.stable[k:]
	} else {
		at := s.volPendingAt()
		seg.Start, seg.End = s.volTimeAt(at), s.volTimeAt(at+cut-stableLen)
		if len(s.stable) > 0 {
			seg.Start = s.stable[0].Start
			s.committedUntil = s.stable[len(s.stable)-1].End
		}
		s.stable = nil
		s.volCommitted += string(full[stableLen:cut])
	}
	seg.Text = clean(string(full[:cut]))
	if !hasSpeech(seg.Text) {
		return nil
	}
	if cut > stableLen && s.volSpk > 0 {
		seg.Speaker = s.volSpk
	}
	s.seq++
	seg.Seq = s.seq
	if !seg.Final {
		seg.Unsettled = s.cfg.FinalsCorrect
		s.volSegs = append(s.volSegs, volSeg{seq: seg.Seq, end: len([]rune(s.volCommitted))})
	}
	return seg
}

func Letters(s string) int { return len(norm(s)) }

func isSpeech(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }

func hasSpeech(s string) bool { return strings.IndexFunc(s, isSpeech) >= 0 }

func norm(s string) []rune {
	var out []rune
	for _, r := range s {
		if isSpeech(r) {
			out = append(out, unicode.ToLower(r))
		}
	}
	return out
}

func joinTokens(toks []Token) string {
	var b strings.Builder
	for _, t := range toks {
		b.WriteString(t.Text)
	}
	return b.String()
}

func alignEnd(a, h string) int {
	end, _ := align(a, h)
	return end
}

type letter struct {
	r   rune
	end int
}

func lettersOf(h []rune) []letter {
	var hs []letter
	for i, r := range h {
		if isSpeech(r) {
			hs = append(hs, letter{unicode.ToLower(r), i + 1})
		}
	}
	return hs
}

func nextRow(prev, cur []int, xr rune, hs []letter) {
	cur[0] = prev[0] + 1
	for j := 1; j <= len(hs); j++ {
		sub := prev[j-1]
		if hs[j-1].r != xr {
			sub++
		}
		cur[j] = min(prev[j]+1, cur[j-1]+1, sub)
	}
}

func firstRow(n int) []int {
	row := make([]int, n)
	for j := range row {
		row[j] = j
	}
	return row
}

func endAfter(hr []rune, hs []letter, j int) int {
	end := 0
	if j > 0 {
		end = hs[j-1].end
	}
	for end < len(hr) && !isSpeech(hr[end]) {
		end++
	}
	return end
}

func align(a, h string) (end, cost int) {
	x, hr := norm(a), []rune(h)
	hs := lettersOf(hr)
	if len(x) == 0 || len(hs) == 0 {
		return 0, len(x)
	}
	prev, cur := firstRow(len(hs)+1), make([]int, len(hs)+1)
	for _, xr := range x {
		nextRow(prev, cur, xr, hs)
		prev, cur = cur, prev
	}
	best := lowest(prev)
	return endAfter(hr, hs, best), prev[best]
}

func lowest(row []int) int {
	best := 0
	for j := range row {
		if row[j] < row[best] {
			best = j
		}
	}
	return best
}

func alignEnds(a string, letters []int, h string) []int {
	x, hr := norm(a), []rune(h)
	hs := lettersOf(hr)
	rows := [][]int{firstRow(len(hs) + 1)}
	for i, xr := range x {
		rows = append(rows, make([]int, len(hs)+1))
		nextRow(rows[i], rows[i+1], xr, hs)
	}
	at := make([]int, len(x)+1)
	j := lowest(rows[len(x)])
	for i := len(x); i > 0; {
		at[i] = j
		switch {
		case j > 0 && hs[j-1].r == x[i-1] && rows[i][j] == rows[i-1][j-1]:
			i, j = i-1, j-1
		case j > 0 && rows[i][j] == rows[i][j-1]+1:
			j--
		case j > 0 && rows[i][j] == rows[i-1][j-1]+1:
			i, j = i-1, j-1
		default:
			i--
		}
	}
	ends := make([]int, len(letters))
	for k, n := range letters {
		if n > 0 {
			ends[k] = endAfter(hr, hs, at[min(n, len(x))])
		}
	}
	return ends
}

func tokenCount(toks []Token, cut int) int {
	k, pos := 0, 0
	for _, t := range toks {
		pos += len([]rune(t.Text))
		if pos > cut {
			break
		}
		k++
	}
	return k
}

var (
	spaceBeforeCJK = regexp.MustCompile(`[\s\p{Zs}]+([，。！？、；：」』）])`)
	spaces         = regexp.MustCompile(`[\s\p{Zs}]+`)
)

func clean(s string) string {
	s = spaceBeforeCJK.ReplaceAllString(s, "$1")
	s = spaces.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func isClauseMark(r rune) bool { return strings.ContainsRune("，、,；;：:", r) }
