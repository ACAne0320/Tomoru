package diarize

import "testing"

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
