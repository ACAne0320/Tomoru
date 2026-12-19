package core

import "tomoru/internal/live"

type TranscriptLine struct {
	Run int
	live.Line
}

type Transcript struct {
	Lines []TranscriptLine
	run   int
}

func (t *Transcript) begin() int {
	t.run++
	return t.run
}

func (t *Transcript) note(run int, ev live.LineEvent) {
	if ev.Kind == live.LineCommitted {
		t.Lines = append(t.Lines, TranscriptLine{Run: run, Line: ev.Line})
		return
	}
	for i := len(t.Lines) - 1; i >= 0; i-- {
		if l := &t.Lines[i]; l.Run == run && l.ID == ev.Line.ID {
			l.Line = ev.Line
			return
		}
	}
}
