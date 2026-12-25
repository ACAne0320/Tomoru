package core

import (
	"context"
	"sync"
	"testing"
	"time"

	"tomoru/internal/live"
	"tomoru/internal/prefs"
)

const lastWords = "最後にもう一言だけ。"

type finishingSession struct {
	cfg     live.Config
	release chan struct{}
	closed  chan struct{}
	once    sync.Once
}

func (s *finishingSession) Finish() {
	l := live.Line{ID: 1, Src: lastWords}
	select {
	case <-s.release:
		l.Tgt, l.Outcome = "最后再说一句。", live.Translated
	case <-s.closed:
		l.Outcome, l.Err = live.Canceled, context.Canceled
	}
	s.cfg.OnLine(live.LineEvent{Kind: live.LineCompleted, Line: l})
}

func (s *finishingSession) Close() { s.once.Do(func() { close(s.closed) }) }

func finishingCore(t *testing.T) (*Core, *fake, func() *finishingSession) {
	t.Helper()
	c, f := newCore(t)
	c.deps.HistoryDir = t.TempDir()
	c.UpdatePrefs(func(p *prefs.Prefs) { p.Onboarded = true; p.History = true })
	var mu sync.Mutex
	var last *finishingSession
	c.SessionController.startSession = func(cfg live.Config, _ func(live.State)) (Session, error) {
		mu.Lock()
		defer mu.Unlock()
		last = &finishingSession{cfg: cfg, release: make(chan struct{}), closed: make(chan struct{})}
		return last, nil
	}
	session := func() *finishingSession {
		mu.Lock()
		defer mu.Unlock()
		return last
	}
	return c, f, session
}

func TestPauseLetsTheLastSentenceFinish(t *testing.T) {
	c, f, session := finishingCore(t)
	c.Start()
	f.until(t, func() bool { return session() != nil })
	s := session()
	s.cfg.OnLine(live.LineEvent{Kind: live.LineCommitted, Line: live.Line{ID: 1, Src: lastWords}})
	f.flush(t, 1)
	c.Stop()
	if c.Running {
		t.Fatal("still running after Pause")
	}
	close(s.release)
	f.ended(t, c)
	select {
	case <-s.closed:
		t.Error("Pause closed the session instead of letting it finish")
	default:
	}
	if got := c.Transcript.Lines; len(got) != 1 || got[0].Outcome != live.Translated {
		t.Errorf("transcript %+v", got)
	}
	if es := recordedEntries(t, c); len(es) != 1 || es[0].Src != lastWords || es[0].Tgt != "最后再说一句。" {
		t.Errorf("history %+v", es)
	}
}

func TestFinishingSessionKeepsItsModel(t *testing.T) {
	c, f, session := finishingCore(t)
	c.Start()
	f.until(t, func() bool { return session() != nil })
	s := session()
	c.runEngines.MT = "local-2b"
	c.Stop()
	if got := c.serving(); got != "local-2b" {
		t.Errorf("serving %q while the paused session still translates", got)
	}
	close(s.release)
	f.ended(t, c)
	if got := c.serving(); got != "" {
		t.Errorf("serving %q after the session closed", got)
	}
}

func pausedMidSentence(t *testing.T) (*Core, *fake, func() *finishingSession, *finishingSession) {
	t.Helper()
	c, f, session := finishingCore(t)
	c.Start()
	f.until(t, func() bool { return session() != nil })
	first := session()
	first.cfg.OnLine(live.LineEvent{Kind: live.LineCommitted, Line: live.Line{ID: 1, Src: lastWords}})
	f.flush(t, 1)
	c.Stop()
	return c, f, session, first
}

func TestStartWhileFinishingWaitsForTheLastSentence(t *testing.T) {
	c, f, session, first := pausedMidSentence(t)
	c.Start()
	if !c.Running || c.State.Phase != live.PhaseStarting || session() != first {
		t.Fatalf("running %v, phase %v, new session %v", c.Running, c.State.Phase, session() != first)
	}
	close(first.release)
	f.until(t, func() bool { return session() != first && len(c.Transcript.Lines) == 1 && c.Transcript.Lines[0].Done() })
	select {
	case <-first.closed:
		t.Error("starting again closed the paused session")
	default:
	}
	if l := c.Transcript.Lines[0]; l.Outcome != live.Translated {
		t.Errorf("old line %+v", l)
	}
	if c.SessionController.ending != nil || !c.Running {
		t.Errorf("ending %v, running %v", c.SessionController.ending, c.Running)
	}
}

func TestStartGivesUpOnASlowLastSentence(t *testing.T) {
	c, f, session, first := pausedMidSentence(t)
	c.SessionController.finishWait = 20 * time.Millisecond
	c.Start()
	f.until(t, func() bool { return session() != first })
	select {
	case <-first.closed:
	default:
		t.Fatal("the new session started with the paused one still open")
	}
	if l := c.Transcript.Lines[0]; l.Outcome != live.Canceled || !c.Running {
		t.Errorf("old line %+v, running %v", l, c.Running)
	}
}

func TestPauseWhileWaitingKeepsPaused(t *testing.T) {
	c, f, session, first := pausedMidSentence(t)
	c.runEngines.MT = "local-2b"
	c.Start()
	c.Stop()
	if c.Running {
		t.Fatal("still running after the second Pause")
	}
	close(first.release)
	f.ended(t, c)
	if session() != first || c.Running {
		t.Errorf("started anyway: running %v", c.Running)
	}
	if got := c.serving(); got != "" {
		t.Errorf("serving %q after the session closed", got)
	}
	if l := c.Transcript.Lines[0]; l.Outcome != live.Translated {
		t.Errorf("old line %+v", l)
	}
}
