package diarize

import (
	"errors"
	"slices"
	"testing"
)

func newTracker(turns chan turn) *Tracker { return &Tracker{turns: turns} }

func TestTrackerTurns(t *testing.T) {
	ch := make(chan turn, 4)
	tr := newTracker(ch)
	tr.started, tr.base = true, 1000
	ch <- turn{at: 1.21, speaker: 1}
	ch <- turn{at: 9.1, speaker: 2}
	ch <- turn{at: 9.1, speaker: 2}

	cut, spk, ok := tr.Poll()
	if !ok || spk != 1 || cut != 1000+int64(1.21*Rate) {
		t.Fatalf("first turn %d %d %v", cut, spk, ok)
	}
	cut, spk, ok = tr.Poll()
	if !ok || spk != 2 || cut != 1000+int64(9.1*Rate) {
		t.Fatalf("second turn %d %d %v", cut, spk, ok)
	}
	if _, _, ok := tr.Poll(); ok {
		t.Fatal("a repeated speaker counts as a turn")
	}
}

func TestSpeakerAtWithoutPoll(t *testing.T) {
	ch := make(chan turn, 4)
	tr := newTracker(ch)
	tr.started, tr.base = true, 0
	ch <- turn{at: 1.21, speaker: 1}
	ch <- turn{at: 9.1, speaker: 2}
	if spk := tr.SpeakerAt(int64(3 * Rate)); spk != 1 {
		t.Errorf("3 seconds in: speaker %d, want 1", spk)
	}
	ch <- turn{at: 12, speaker: 1}
	if spk := tr.SpeakerAt(int64(20 * Rate)); spk != 1 {
		t.Errorf("20 seconds in: speaker %d, want 1", spk)
	}
	if got := len(tr.at); got != 3 {
		t.Errorf("%d turns recorded, want 3", got)
	}
}

func TestSpeakersNumberedAsHeard(t *testing.T) {
	ch := make(chan turn, 4)
	tr := newTracker(ch)
	tr.started = true
	ch <- turn{at: 1, speaker: 3}
	ch <- turn{at: 2, speaker: 4}
	ch <- turn{at: 3, speaker: 1}
	ch <- turn{at: 4, speaker: 3}
	var got []int
	for {
		_, spk, ok := tr.Poll()
		if !ok {
			break
		}
		got = append(got, spk)
	}
	if want := []int{1, 2, 3, 1}; !slices.Equal(got, want) {
		t.Errorf("speakers %v, want %v", got, want)
	}
}

func TestLateStoppedWhileLoading(t *testing.T) {
	release := make(chan struct{})
	arrived := make(chan struct{})
	l := StartLate(func() (*Tracker, error) {
		<-release
		defer close(arrived)
		return newTracker(make(chan turn, 1)), nil
	})
	l.Observe([]byte{0, 0}, 0)
	l.Stop()
	close(release)
	<-arrived
	l.Observe([]byte{0, 0}, 1)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.t != nil {
		t.Error("a stopped session took the tracker that arrived late")
	}
	if len(l.que) != 0 {
		t.Error("a stopped session buffered audio")
	}
}

func TestPushNeverWaits(t *testing.T) {
	c := &Client{audio: make(chan string, behind)}
	pcm := make([]byte, 3200)
	for range behind {
		if err := c.Push(pcm); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Push(pcm); !errors.Is(err, errBehind) {
		t.Fatalf("a full queue gave %v", err)
	}
}
