package live

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"tomoru/internal/engine"
	"tomoru/internal/translate"
)

func correcting(tr translate.Translator, got *lifecycleLog) *Session {
	return newSession(Config{CommitVolatileSentences: true, FinalsEndUtterances: true, FinalsCorrect: true, Src: "en", Tgt: "zh", Translator: tr, OnLine: got.onLine}, got.onState)
}

func rough(s *Session, at float64, text string) {
	s.handle(engine.Event{Type: engine.EventResult, Start: at, End: at + 1, Tokens: []engine.Token{{Text: text}}})
}

func settled(s *Session, at float64, text string) {
	ev := engine.Event{Type: engine.EventResult, Final: true, Start: at, End: at + 1}
	if text != "" {
		end := at + 1
		for _, word := range strings.SplitAfter(text, " ") {
			ev.Tokens = append(ev.Tokens, engine.Token{Text: word, Start: &at, End: &end})
		}
	}
	s.handle(ev)
}

func last(events []LineEvent) LineEvent { return events[len(events)-1] }

func TestCorrectedLineIsTranslatedAgain(t *testing.T) {
	for _, c := range []struct {
		name, final, src, tgt string
		asked                 int
	}{
		{"other words", "It undermines us. ", "It undermines us.", "<It undermines us.>", 2},
		{"other marks", "It, under mines us! ", "It, under mines us!", "<it under mines us.>", 1},
		{"no words", "", "it under mines us.", "<it under mines us.>", 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			var got lifecycleLog
			asked := 0
			s := correcting(translateFunc(func(_ context.Context, r translate.Request, delta func(string)) (string, error) {
				got.mu.Lock()
				asked++
				got.mu.Unlock()
				delta("<")
				return "<" + r.Text + ">", nil
			}), &got)
			t.Cleanup(func() { s.Stop(); s.wait() })
			rough(s, 1, "it under mines us. ")
			waitFor(t, &got.mu, func() bool {
				return len(got.state.Lines) == 1 && got.state.Lines[0].Outcome == Translated
			})
			got.mu.Lock()
			if got.completed() != 0 || last(got.events).Kind != LineProgress || last(got.events).Line.Done() {
				t.Errorf("a line awaiting its final completed: %+v", got.events)
			}
			before := len(got.events)
			got.mu.Unlock()
			settled(s, 1, c.final)
			waitFor(t, &got.mu, func() bool { return got.completed() == 1 })
			got.mu.Lock()
			defer got.mu.Unlock()
			checkLifecycle(t, got.events, 1)
			for _, e := range got.events[before:] {
				if e.Line.Tgt == "<" || e.Line.Tgt == "" {
					t.Errorf("the translation went away while asking again: %+v", e)
				}
			}
			if l := last(got.events).Line; l.Src != c.src || l.Tgt != c.tgt || asked != c.asked {
				t.Errorf("%+v, asked %d", l, asked)
			}
		})
	}
}

func TestCorrectedWhileTranslating(t *testing.T) {
	var got lifecycleLog
	started, release := make(chan struct{}, 2), make(chan struct{})
	s := correcting(translateFunc(func(_ context.Context, r translate.Request, _ func(string)) (string, error) {
		started <- struct{}{}
		<-release
		return "<" + r.Text + ">", nil
	}), &got)
	t.Cleanup(func() { s.Stop(); s.wait() })
	rough(s, 1, "it under mines us. ")
	waitSignal(t, started)
	settled(s, 1, "It undermines us. ")
	close(release)
	waitFor(t, &got.mu, func() bool { return got.completed() == 1 })
	got.mu.Lock()
	defer got.mu.Unlock()
	checkLifecycle(t, got.events, 1)
	if l := last(got.events).Line; l.Src != "It undermines us." || l.Tgt != "<It undermines us.>" || l.Outcome != Translated {
		t.Errorf("%+v", l)
	}
}

func TestFailedCorrectionKeepsTheTranslation(t *testing.T) {
	var got lifecycleLog
	s := correcting(translateFunc(func(_ context.Context, r translate.Request, _ func(string)) (string, error) {
		if r.Text == "It undermines us." {
			return "", errors.New("down")
		}
		return "first", nil
	}), &got)
	t.Cleanup(func() { s.Stop(); s.wait() })
	rough(s, 1, "it under mines us. ")
	waitFor(t, &got.mu, func() bool { return len(got.state.Lines) == 1 && got.state.Lines[0].Outcome == Translated })
	settled(s, 1, "It undermines us. ")
	waitFor(t, &got.mu, func() bool { return got.completed() == 1 })
	got.mu.Lock()
	defer got.mu.Unlock()
	if l := last(got.events).Line; l.Src != "It undermines us." || l.Tgt != "first" || l.Outcome != Translated || l.Err != nil {
		t.Errorf("%+v", l)
	}
}

func TestEndingBeforeTheFinalKeepsTheTranslation(t *testing.T) {
	for name, end := range map[string]func(*Session){"pause": (*Session).Finish, "close": (*Session).Close} {
		t.Run(name, func(t *testing.T) {
			var got lifecycleLog
			s := correcting(upper{}, &got)
			rough(s, 1, "it under mines us. ")
			waitFor(t, &got.mu, func() bool { return len(got.state.Lines) == 1 && got.state.Lines[0].Outcome == Translated })
			end(s)
			got.mu.Lock()
			defer got.mu.Unlock()
			checkLifecycle(t, got.events, 1)
			if l := last(got.events).Line; got.completed() != 1 || l.Outcome != Translated || l.Tgt == "" {
				t.Errorf("%+v", l)
			}
		})
	}
}

func TestHangingUpKeepsWhatWasHeard(t *testing.T) {
	var got lifecycleLog
	s := correcting(upper{}, &got)
	t.Cleanup(func() { s.Stop(); s.wait() })
	rough(s, 1, "it under mines us. Hello world")
	s.handle(engine.Event{Type: engine.EventHungUp})
	waitFor(t, &got.mu, func() bool { return got.completed() == 2 })
	rough(s, 20, "another one. ")
	settled(s, 20, "Another one. ")
	waitFor(t, &got.mu, func() bool { return got.completed() == 3 })
	got.mu.Lock()
	defer got.mu.Unlock()
	checkLifecycle(t, got.events, 3)
	var said []string
	for _, l := range got.state.Lines {
		said = append(said, l.Src)
	}
	if want := []string{"it under mines us.", "Hello world", "Another one."}; !slices.Equal(said, want) || got.state.Pending != "" {
		t.Errorf("%q, pending %q", said, got.state.Pending)
	}
}

func TestCorrectionsCompleteEveryLineOnce(t *testing.T) {
	t.Parallel()
	for seed := range uint64(150) {
		rnd := rand.New(rand.NewPCG(seed, 1))
		var mu sync.Mutex
		roll := func(n int) int {
			mu.Lock()
			defer mu.Unlock()
			return rnd.IntN(n)
		}
		var got lifecycleLog
		s := correcting(translateFunc(func(ctx context.Context, r translate.Request, delta func(string)) (string, error) {
			delta(fmt.Sprint("part ", roll(1000)))
			select {
			case <-time.After(time.Duration(roll(400)) * time.Microsecond):
			case <-ctx.Done():
				return "", ctx.Err()
			}
			if roll(5) == 0 {
				return "", errors.New("down")
			}
			return "<" + r.Text + ">", nil
		}), &got)
		for i := range 25 {
			at := float64(i * 2)
			rough(s, at, fmt.Sprintf("sentence %d has roug words. ", i))
			time.Sleep(time.Duration(roll(300)) * time.Microsecond)
			settled(s, at, []string{"", fmt.Sprintf("Sentence %d has rough words. ", i), fmt.Sprintf("Sentence %d has roug words! And more. ", i)}[roll(3)])
		}
		ended := make(chan struct{})
		go func() {
			if seed%2 == 0 {
				s.Finish()
			} else {
				s.Close()
			}
			close(ended)
		}()
		select {
		case <-ended:
		case <-time.After(10 * time.Second):
			t.Fatalf("seed %d: the session never ended", seed)
		}
		got.mu.Lock()
		lines := 0
		for _, e := range got.events {
			if e.Kind == LineCommitted {
				lines++
			}
			if seed%2 == 0 && e.Line.Outcome == Canceled {
				t.Errorf("seed %d: pausing canceled %+v", seed, e.Line)
			}
		}
		checkLifecycle(t, got.events, lines)
		if lines < 25 || got.completed() != lines || len(s.active) != 0 {
			t.Errorf("seed %d: %d lines, %d completed, %d left", seed, lines, got.completed(), len(s.active))
		}
		got.mu.Unlock()
	}
}

func TestNewSentencesGoBeforeCorrections(t *testing.T) {
	var got lifecycleLog
	var order []string
	started, release := make(chan struct{}, 16), make(chan struct{}, 16)
	s := correcting(translateFunc(func(_ context.Context, r translate.Request, _ func(string)) (string, error) {
		got.mu.Lock()
		order = append(order, r.Text)
		got.mu.Unlock()
		started <- struct{}{}
		<-release
		return "<" + r.Text + ">", nil
	}), &got)
	t.Cleanup(func() { close(release); s.Stop(); s.wait() })
	rough(s, 1, "it under mines us. ")
	waitSignal(t, started)
	release <- struct{}{}
	waitFor(t, &got.mu, func() bool { return len(got.state.Lines) == 1 && got.state.Lines[0].Outcome == Translated })
	rough(s, 3, "it under mines us. Bizzy now. ")
	waitSignal(t, started)
	settled(s, 1, "It undermines us. Busy now. ")
	rough(s, 5, "a new sentence. ")
	release <- struct{}{}
	waitSignal(t, started)
	got.mu.Lock()
	defer got.mu.Unlock()
	if last := order[len(order)-1]; last != "a new sentence." {
		t.Errorf("asked in order %q", order)
	}
}

func TestSameWords(t *testing.T) {
	for _, c := range []struct {
		a, b, lang string
		want       bool
	}{
		{"それなんでわかる。", "それ、なんでわかる。", "ja", true},
		{"それなんでわかる。", "それ、なんでわかる？", "ja", false},
		{"it under mines us.", "It undermines us.", "en", false},
		{"she left", "She left.", "en", true},
		{"she left.", "She left?", "en", false},
	} {
		if got := sameWords(c.a, c.b, c.lang); got != c.want {
			t.Errorf("%q, %q: %v", c.a, c.b, got)
		}
	}
}
