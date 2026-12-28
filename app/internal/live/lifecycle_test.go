package live

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"tomoru/internal/asr"
	"tomoru/internal/asr/batch"
	"tomoru/internal/engine"
	"tomoru/internal/translate"
)

type translateFunc func(context.Context, translate.Request, func(string)) (string, error)

func (f translateFunc) Translate(ctx context.Context, r translate.Request, delta func(string)) (string, error) {
	return f(ctx, r, delta)
}

type lifecycleLog struct {
	mu     sync.Mutex
	events []LineEvent
	state  State
}

func (l *lifecycleLog) onLine(e LineEvent) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, e)
}

func (l *lifecycleLog) onState(st State) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.state = st
}

func (l *lifecycleLog) completed() int {
	n := 0
	for _, e := range l.events {
		if e.Kind == LineCompleted {
			n++
		}
	}
	return n
}

func commitSentence(s *Session, id int) {
	start, end := float64(id*2), float64(id*2+1)
	s.handle(engine.Event{Type: "result", Final: true, Tokens: []engine.Token{{
		Text: fmt.Sprintf("これは第%d文です。", id), Start: &start, End: &end,
	}}})
}

func waitSignal(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for worker")
	}
}

func TestLineEventsBacklogAndOverflow(t *testing.T) {
	for _, count := range []int{12, 66} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			started, release := make(chan struct{}), make(chan struct{})
			var first sync.Once
			tr := translateFunc(func(ctx context.Context, r translate.Request, delta func(string)) (string, error) {
				first.Do(func() { close(started) })
				select {
				case <-release:
				case <-ctx.Done():
					return "", ctx.Err()
				}
				delta("partial")
				return "translated " + r.Text, nil
			})
			var got lifecycleLog
			s := newSession(Config{CommitVolatileSentences: true, Src: "ja", Tgt: "zh", Translator: tr, OnLine: got.onLine}, got.onState)
			t.Cleanup(func() { s.Stop(); s.wait() })
			commitSentence(s, 1)
			waitSignal(t, started)
			for id := 2; id <= count; id++ {
				commitSentence(s, id)
			}
			waitFor(t, &got.mu, func() bool { return got.state.Stats.Lines == count })
			got.mu.Lock()
			if len(got.state.Lines) != MaxLines || got.state.Lines[0].ID != count-MaxLines+1 {
				t.Errorf("display snapshot did not evict older lines: %+v", got.state.Lines)
			}
			if count == 66 {
				last := got.events[len(got.events)-1]
				if got.completed() != 1 || last.Kind != LineCompleted || last.Line.ID != 66 || last.Line.Err != ErrBehind {
					t.Errorf("overflow final event missing: %+v", got.events)
				}
			}
			got.mu.Unlock()
			close(release)
			waitFor(t, &got.mu, func() bool { return got.completed() == count })
			s.Stop()
			s.wait()
			checkLifecycle(t, got.events, count)
			for _, e := range got.events {
				if e.Kind == LineCompleted && e.Line.Err == nil && e.Line.Tgt != "translated "+e.Line.Src {
					t.Errorf("lost translation for evicted sentence: %+v", e)
				}
			}
		})
	}
}

func checkLifecycle(t *testing.T, events []LineEvent, count int) {
	t.Helper()
	committed, completed := map[int]bool{}, map[int]bool{}
	for _, e := range events {
		id := e.Line.ID
		if id < 1 || id > count {
			t.Errorf("unexpected ID: %+v", e)
		}
		switch e.Kind {
		case LineCommitted:
			if committed[id] || e.Line.Done() {
				t.Errorf("duplicate or already final commit: %+v", e)
			}
			committed[id] = true
		case LineProgress:
			if !committed[id] || completed[id] || e.Line.Done() {
				t.Errorf("progress outside line lifetime: %+v", e)
			}
		case LineCompleted:
			if !committed[id] || completed[id] || !e.Line.Done() {
				t.Errorf("missing commit or duplicate completion: %+v", e)
			}
			completed[id] = true
		default:
			t.Errorf("unknown event: %+v", e)
		}
	}
	if len(committed) != count || len(completed) != count {
		t.Errorf("committed %d, completed %d; want %d", len(committed), len(completed), count)
	}
}

func TestStopPreservesPartialAndWaitsForWorker(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	tr := translateFunc(func(ctx context.Context, _ translate.Request, delta func(string)) (string, error) {
		delta("partial")
		close(started)
		<-ctx.Done()
		<-release
		delta("late delta")
		return "late completion", nil
	})
	var got lifecycleLog
	s := newSession(Config{CommitVolatileSentences: true, Src: "ja", Tgt: "zh", Translator: tr, OnLine: got.onLine}, got.onState)
	commitSentence(s, 1)
	waitSignal(t, started)
	for id := 2; id <= 12; id++ {
		commitSentence(s, id)
	}
	s.Stop()
	waitFor(t, &got.mu, func() bool { return got.completed() == 12 })
	waited := make(chan struct{})
	go func() { s.wait(); close(waited) }()
	select {
	case <-waited:
		t.Fatal("Wait returned before the translator finished")
	default:
	}
	close(release)
	waitSignal(t, waited)
	commitSentence(s, 13)
	checkLifecycle(t, got.events, 12)
	for _, e := range got.events {
		if e.Kind != LineCompleted {
			continue
		}
		if e.Line.Err != context.Canceled {
			t.Errorf("completion: %+v", e)
		}
		if e.Line.ID == 1 && e.Line.Tgt != "partial" {
			t.Errorf("partial lost: %+v", e)
		}
		if e.Line.ID > 1 && e.Line.Tgt != "" {
			t.Errorf("queued line translated after stop: %+v", e)
		}
	}
	if got.state.Phase != PhaseStopped {
		t.Errorf("phase = %q", got.state.Phase)
	}
}

func TestParentCancellationJoinsDraftAndRejectsLateResult(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started, release := make(chan struct{}), make(chan struct{})
	tr := translateFunc(func(ctx context.Context, r translate.Request, _ func(string)) (string, error) {
		if !r.Draft {
			t.Error("unexpected committed translation")
		}
		close(started)
		<-ctx.Done()
		<-release
		return "late draft", nil
	})
	var got lifecycleLog
	s := newSession(Config{CommitVolatileSentences: true, Context: ctx, Src: "ja", Tgt: "zh", Translator: tr, Draft: true}, got.onState)
	s.handle(engine.Event{Type: "result", Start: 0, End: 1, Tokens: []engine.Token{{Text: "今日は新しいゲーム"}}})
	waitSignal(t, started)
	cancel()
	waitFor(t, &got.mu, func() bool { return got.state.Phase == PhaseStopped })
	waited := make(chan struct{})
	go func() { s.wait(); close(waited) }()
	select {
	case <-waited:
		t.Fatal("Wait returned before the draft finished")
	default:
	}
	close(release)
	waitSignal(t, waited)
	if got.state.Draft != "" || got.state.Err != context.Canceled {
		t.Errorf("late draft or wrong cancellation: %+v", got.state)
	}
}

func TestCallbackCanStopWithoutDeadlock(t *testing.T) {
	stopped := make(chan struct{})
	var s *Session
	var events []LineEvent
	s = newSession(Config{CommitVolatileSentences: true, Src: "ja", Tgt: "zh", Translator: upper{}, OnLine: func(e LineEvent) {
		events = append(events, e)
		if e.Kind == LineCommitted {
			s.Stop()
			close(stopped)
		}
	}}, nil)
	commitSentence(s, 1)
	waitSignal(t, stopped)
	s.wait()
	checkLifecycle(t, events, 1)
}

func TestCanceledLineRetainsDraft(t *testing.T) {
	var got lifecycleLog
	tr := translateFunc(func(ctx context.Context, r translate.Request, _ func(string)) (string, error) {
		if r.Draft {
			return "available draft", nil
		}
		<-ctx.Done()
		return "", ctx.Err()
	})
	s := newSession(Config{CommitVolatileSentences: true, Src: "ja", Tgt: "zh", Translator: tr, Draft: true, OnLine: got.onLine}, got.onState)
	s.handle(engine.Event{Type: "result", Start: 0, End: 1, Tokens: []engine.Token{{Text: "今日は新しいゲーム"}}})
	waitFor(t, &got.mu, func() bool { return got.state.Draft == "available draft" })
	s.handle(engine.Event{Type: "result", Start: 0, End: 2, Tokens: []engine.Token{{Text: "今日は新しいゲームをやります。"}}})
	s.Stop()
	s.wait()
	checkLifecycle(t, got.events, 1)
	last := got.events[len(got.events)-1]
	if last.Line.Draft != "available draft" || last.Line.Tgt != "" || last.Line.Err != context.Canceled {
		t.Errorf("canceled draft not retained: %+v", last)
	}
}

func TestCommittedSentenceDiscardsStaleDraft(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	tr := translateFunc(func(ctx context.Context, r translate.Request, delta func(string)) (string, error) {
		if !r.Draft {
			return "final translation", nil
		}
		close(started)
		select {
		case <-release:
		case <-ctx.Done():
			return "", ctx.Err()
		}
		return "stale draft", nil
	})
	var got lifecycleLog
	s := newSession(Config{CommitVolatileSentences: true, Src: "ja", Tgt: "zh", Translator: tr, Draft: true, OnLine: got.onLine}, got.onState)
	s.handle(engine.Event{Type: "result", Start: 0, End: 1, Tokens: []engine.Token{{Text: "今日は新しいゲーム"}}})
	waitSignal(t, started)
	s.handle(engine.Event{Type: "result", Start: 0, End: 2, Tokens: []engine.Token{{Text: "今日は新しいゲームをやります。"}}})
	close(release)
	waitFor(t, &got.mu, func() bool { return got.completed() == 1 })
	waitFor(t, &s.mu, func() bool { return !s.draft.running })
	s.Stop()
	s.wait()
	if got.state.Draft != "" || got.state.Lines[0].Draft != "" {
		t.Errorf("stale draft displayed: %+v", got.state)
	}
	checkLifecycle(t, got.events, 1)
}

type delayedChild struct {
	aborted   atomic.Bool
	requested chan struct{}
	done      chan struct{}
	once      sync.Once
}

func (p *delayedChild) Finalize(float64) error { return nil }
func (p *delayedChild) Stop()                  { p.once.Do(func() { close(p.requested) }) }
func (p *delayedChild) Abort()                 { p.aborted.Store(true); p.Stop() }
func (p *delayedChild) Done() <-chan struct{}  { return p.done }
func (p *delayedChild) Err() error             { return nil }

func TestCancellationDuringProcessStartup(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	s := newStartingSession(Config{Context: ctx, Translator: upper{}}, nil)
	cancel()
	child := &delayedChild{requested: make(chan struct{}), done: make(chan struct{})}
	s.installProcesses(child, child)
	close(s.started)
	waitSignal(t, child.requested)
	waitSignal(t, s.workersDone)
	waited := make(chan struct{})
	go func() { s.wait(); close(waited) }()
	select {
	case <-waited:
		t.Fatal("Wait returned before the child exited")
	default:
	}
	close(child.done)
	waitSignal(t, waited)
}

func TestLineMetadataCapturedBeforeDelayedDispatch(t *testing.T) {
	type metadata struct {
		Scene   string
		Enabled bool
	}
	var source atomic.Pointer[metadata]
	oldPolicy := &metadata{Scene: "old scene", Enabled: true}
	newPolicy := &metadata{Scene: "new scene", Enabled: false}
	source.Store(oldPolicy)
	var captures atomic.Int32
	started, release := make(chan struct{}), make(chan struct{})
	var events []LineEvent
	s := newSession(Config{CommitVolatileSentences: true, Src: "ja", Tgt: "zh", Translator: upper{}, LineMetadata: func() any {
		captures.Add(1)
		return source.Load()
	}, OnLine: func(ev LineEvent) { events = append(events, ev) }}, func(st State) {
		if st.Phase == PhaseListening && st.Stats.Lines == 0 {
			close(started)
			<-release
		}
	})
	s.handle(engine.Event{Type: "state", State: "listening"})
	waitSignal(t, started)
	commitSentence(s, 1)
	source.Store(newPolicy)
	commitSentence(s, 2)
	waitFor(t, &s.mu, func() bool { return len(s.active) == 0 })
	s.Stop()
	close(release)
	s.wait()
	checkLifecycle(t, events, 2)
	if captures.Load() != 2 {
		t.Fatalf("metadata capture count = %d; want once per commit", captures.Load())
	}
	for _, ev := range events {
		want := oldPolicy
		if ev.Line.ID == 2 {
			want = newPolicy
		}
		if ev.Metadata != want {
			t.Errorf("metadata changed between commitment and dispatch: %+v; want %+v", ev, want)
		}
	}
}

type startupRecognizer struct{ *delayedChild }

func (*startupRecognizer) Audio(engine.Event) error { return nil }

func TestFailedStartDrainsSynchronousRecognizerEvents(t *testing.T) {
	callbackStarted, release := make(chan struct{}), make(chan struct{})
	returned := make(chan error, 1)
	var events []LineEvent
	child := &delayedChild{requested: make(chan struct{}), done: make(chan struct{})}
	go func() { <-child.requested; close(child.done) }()
	cfg := Config{Engine: filepath.Join(t.TempDir(), "missing-engine"), Src: "ja", Tgt: "zh", Translator: upper{}, Recognize: func(_ string, onEvent func(engine.Event)) (asr.Recognizer, error) {
		start, end := 0.0, 1.0
		onEvent(engine.Event{Type: "result", Final: true, Tokens: []engine.Token{{Text: "これは最初の文です。", Start: &start, End: &end}}})
		return &startupRecognizer{child}, nil
	}, OnLine: func(ev LineEvent) {
		events = append(events, ev)
		if ev.Kind == LineCommitted {
			close(callbackStarted)
			<-release
		}
	}}
	go func() {
		s, err := Start(cfg, nil)
		if s != nil {
			s.Stop()
			s.wait()
		}
		returned <- err
	}()
	waitSignal(t, callbackStarted)
	select {
	case <-returned:
		t.Fatal("failed Start returned while its line callback was still running")
	default:
	}
	close(release)
	select {
	case err := <-returned:
		if err == nil {
			t.Fatal("missing engine did not fail startup")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("startup cleanup did not finish")
	}
	checkLifecycle(t, events, 1)
	select {
	case <-child.done:
	default:
		t.Fatal("failed Start left its recognizer alive")
	}
}

func hearing(s *Session, text string) {
	start := 9.0
	s.handle(engine.Event{Type: "result", Tokens: []engine.Token{{Text: text, Start: &start}}, End: 10})
}

func TestFinishKeepsSentenceInProgress(t *testing.T) {
	release := make(chan struct{})
	tr := translateFunc(func(ctx context.Context, r translate.Request, _ func(string)) (string, error) {
		select {
		case <-release:
		case <-ctx.Done():
			return "", ctx.Err()
		}
		return "译 " + r.Text, nil
	})
	var got lifecycleLog
	s := newSession(Config{CommitVolatileSentences: true, Src: "ja", Tgt: "zh", Translator: tr, OnLine: got.onLine}, got.onState)
	commitSentence(s, 1)
	hearing(s, "最後にもう一つだけ")
	finished := make(chan struct{})
	go func() { s.Finish(); close(finished) }()
	waitFor(t, &got.mu, func() bool {
		for _, e := range got.events {
			if e.Kind == LineCommitted && e.Line.Src == "最後にもう一つだけ" {
				return true
			}
		}
		return false
	})
	hearing(s, "最後にもう一つだけ言います")
	select {
	case <-finished:
		t.Fatal("Finish returned before the translations ended")
	default:
	}
	close(release)
	waitSignal(t, finished)
	checkLifecycle(t, got.events, 2)
	for _, e := range got.events {
		if e.Kind == LineCompleted && (e.Line.Outcome != Translated || e.Line.Tgt != "译 "+e.Line.Src) {
			t.Errorf("not translated through: %+v", e)
		}
	}
	if got.state.Phase != PhaseStopped {
		t.Errorf("phase = %q", got.state.Phase)
	}
}

func TestFinishKeepsUnconfirmedText(t *testing.T) {
	partial := func(text, preview string) engine.Event {
		ev := engine.Event{Type: engine.EventResult, Start: 1, End: 3, Preview: preview}
		if text != "" {
			ev.Tokens = []engine.Token{{Text: text}}
		}
		return ev
	}
	start, end := 1.0, 3.0
	final := engine.Event{Type: engine.EventResult, Final: true, Start: 1, End: 3,
		Tokens: []engine.Token{{Text: "今日はいい天気です", Start: &start, End: &end}}}
	for _, c := range []struct {
		name   string
		events []engine.Event
		want   []string
	}{
		{"nothing confirmed", []engine.Event{partial("", "今日はいい天気")}, []string{"今日はいい天気"}},
		{"partly confirmed", []engine.Event{partial("今日は", "いい天気")}, []string{"今日はいい天気"}},
		{"spaces", []engine.Event{partial(" The weather", " is nice today")}, []string{"The weather is nice today"}},
		{"only the latest", []engine.Event{partial("今日は", "いいペンキ"), partial("今日は", "いい天気")}, []string{"今日はいい天気"}},
		{"gone from the screen", []engine.Event{partial("", "うん"), partial("", "")}, nil},
		{"confirmed since", []engine.Event{partial("今日は", "いい天気"), final}, []string{"今日はいい天気です"}},
		{"first sentence committed", []engine.Event{partial("皆さん、こんばんは。今日は", "新しい"), partial("", "皆さん、こんばんは。今日は新しいボス")},
			[]string{"皆さん、こんばんは。", "今日は新しいボス"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var got lifecycleLog
			s := newSession(Config{CommitVolatileSentences: true, Src: "ja", Tgt: "zh", Translator: upper{}, OnLine: got.onLine}, got.onState)
			for _, ev := range c.events {
				s.handle(ev)
			}
			s.Finish()
			got.mu.Lock()
			defer got.mu.Unlock()
			var kept []string
			for _, l := range got.state.Lines {
				kept = append(kept, l.Src)
				if l.Outcome != Translated {
					t.Errorf("%q not translated: %v", l.Src, l.Outcome)
				}
			}
			if !slices.Equal(kept, c.want) {
				t.Errorf("kept %q, want %q", kept, c.want)
			}
			if left := got.state.PendingText(); left != "" {
				t.Errorf("still pending: %q", left)
			}
		})
	}
}

func TestFinishWithNothingLeftStopsAtOnce(t *testing.T) {
	var got lifecycleLog
	s := newSession(Config{Src: "ja", Tgt: "zh", Translator: upper{}, OnLine: got.onLine}, got.onState)
	finished := make(chan struct{})
	go func() { s.Finish(); close(finished) }()
	waitSignal(t, finished)
	if len(got.events) != 0 || got.state.Phase != PhaseStopped {
		t.Errorf("events %+v, phase %q", got.events, got.state.Phase)
	}
}

func TestStopDuringFinishCancels(t *testing.T) {
	started := make(chan struct{})
	tr := translateFunc(func(ctx context.Context, _ translate.Request, _ func(string)) (string, error) {
		close(started)
		<-ctx.Done()
		return "", ctx.Err()
	})
	var got lifecycleLog
	s := newSession(Config{CommitVolatileSentences: true, Src: "ja", Tgt: "zh", Translator: tr, OnLine: got.onLine}, got.onState)
	commitSentence(s, 1)
	waitSignal(t, started)
	finished := make(chan struct{})
	go func() { s.Finish(); close(finished) }()
	s.Close()
	waitSignal(t, finished)
	checkLifecycle(t, got.events, 1)
	if e := got.events[len(got.events)-1]; e.Line.Outcome != Canceled {
		t.Errorf("last event %+v", e)
	}
}

type heldDecoder struct {
	asked chan struct{}
	done  chan struct{}
	once  sync.Once
}

func (d *heldDecoder) Decode(ctx context.Context, _ []byte) ([]batch.Piece, error) {
	d.asked <- struct{}{}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-d.done:
		return nil, errors.New("stopped")
	}
}
func (d *heldDecoder) Stop()                 { d.once.Do(func() { close(d.done) }) }
func (d *heldDecoder) Done() <-chan struct{} { return d.done }
func (d *heldDecoder) Err() error            { return nil }

func TestCloseAbortsTheRecognizer(t *testing.T) {
	for _, tt := range []struct {
		name  string
		first func(*Session)
		late  bool
	}{
		{"while it decodes", func(*Session) {}, false},
		{"after Finish", func(s *Session) { go s.Finish(); waitFinishing(s) }, false},
		{"after the engine failed", func(s *Session) { s.stop(errors.New("the engine failed")) }, false},
		{"installed after the cancel", func(s *Session) { s.Stop() }, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			translating := make(chan struct{})
			tr := translateFunc(func(ctx context.Context, _ translate.Request, _ func(string)) (string, error) {
				close(translating)
				<-ctx.Done()
				return "", ctx.Err()
			})
			dec := &heldDecoder{asked: make(chan struct{}, 100), done: make(chan struct{})}
			r := batch.Start(dec, batch.Caps{Volatile: .4, Gap: .5, Longest: 12}, func(engine.Event) {})
			r.Voice(engine.Event{Type: "voice", On: true})
			for range 10 {
				r.Audio(engine.Event{Type: "audio", PCM: base64.StdEncoding.EncodeToString(make([]byte, 3200))})
			}
			waitSignal(t, dec.asked)
			var got lifecycleLog
			s := newSession(Config{Src: "ja", Tgt: "zh", Translator: tr, OnLine: got.onLine}, got.onState)
			if !tt.late {
				s.installProcesses(nil, r)
			}
			commitSentence(s, 1)
			waitSignal(t, translating)
			tt.first(s)
			if tt.late {
				s.installProcesses(nil, r)
			}
			closed := make(chan struct{})
			go func() { s.Close(); close(closed) }()
			waitSignal(t, closed)
			if r.Err() != nil {
				t.Errorf("reported %v", r.Err())
			}
			checkLifecycle(t, got.events, 1)
		})
	}
}

func waitFinishing(s *Session) {
	for !s.finishing.Load() {
		time.Sleep(time.Millisecond)
	}
}

func TestFinishDrainsTheRecognizer(t *testing.T) {
	var got lifecycleLog
	s := newSession(Config{Src: "ja", Tgt: "zh", Translator: upper{}, OnLine: got.onLine}, got.onState)
	rec := &delayedChild{requested: make(chan struct{}), done: make(chan struct{})}
	s.installProcesses(nil, rec)
	commitSentence(s, 1)
	finished := make(chan struct{})
	go func() { s.Finish(); close(finished) }()
	waitSignal(t, rec.requested)
	waitFor(t, &got.mu, func() bool { return got.state.Phase == PhaseStopped })
	select {
	case <-finished:
		t.Error("Finish did not wait for the recognizer")
	default:
	}
	close(rec.done)
	waitSignal(t, finished)
	if rec.aborted.Load() {
		t.Error("Finish aborted the recognizer")
	}
	if e := got.events[len(got.events)-1]; e.Line.Outcome != Translated {
		t.Errorf("last event %+v", e)
	}
}
