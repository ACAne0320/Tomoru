package live

import (
	"slices"
	"strings"
	"time"
	"unicode"

	"tomoru/internal/lang"
)

func (s *Session) settleLocked(st *State, seq int, text string) {
	for _, x := range s.active {
		if x.seq == seq && x.unsettled {
			s.settleLineLocked(st, x, text)
			return
		}
	}
}

func (s *Session) settleLineLocked(st *State, x activeLine, text string) {
	x.unsettled = false
	said := x.Src
	if text != "" {
		x.Src, x.BeforeGlossary = text, ""
		if src, _ := s.terms(text); src != text {
			x.Src, x.BeforeGlossary = src, text
		}
	}
	if x.translating {
		s.keepLineLocked(st, x)
		return
	}
	if x.Outcome != Untranslated && !sameWords(said, x.Src, x.Lang) &&
		s.enqueueLocked(&x, queued{Line: x.Line, seq: x.seq, at: time.Now(), dialogue: x.dialogue, again: true}) {
		s.keepLineLocked(st, x)
		return
	}
	s.endLineLocked(st, x)
}

func (s *Session) settleAll() {
	s.update(func(st *State) {
		ids := make([]int, 0, len(s.active))
		for id, x := range s.active {
			if x.unsettled {
				ids = append(ids, id)
			}
		}
		slices.Sort(ids)
		for _, id := range ids {
			s.settleLineLocked(st, s.active[id], "")
		}
	})
}

func (s *Session) enqueueLocked(x *activeLine, q queued) bool {
	x.translating = true
	s.active[x.ID] = *x
	to := s.queue
	if q.again {
		to = s.again
	}
	select {
	case to <- q:
		return true
	default:
		x.translating = false
		s.active[x.ID] = *x
		return false
	}
}

func (s *Session) endLineLocked(st *State, x activeLine) {
	if x.unsettled {
		s.keepLineLocked(st, x)
		return
	}
	delete(s.active, x.ID)
	lineOf(st, x.ID, func(line *Line) { *line = x.Line })
	s.emitLineLocked(LineCompleted, x.Line, x.metadata)
}

func (s *Session) keepLineLocked(st *State, x activeLine) {
	s.active[x.ID] = x
	lineOf(st, x.ID, func(line *Line) { *line = x.Line })
	open := x.Line
	open.Outcome, open.Err = Translating, nil
	if x.Done() && x.Tgt != "" {
		open.Draft = ""
	}
	s.emitLineLocked(LineProgress, open, x.metadata)
}

func (s *Session) translatingLocked() bool {
	for _, x := range s.active {
		if x.translating {
			return true
		}
	}
	return false
}

func sameWords(a, b, code string) bool {
	if asks(a) != asks(b) {
		return false
	}
	if !lang.Spaced(code) {
		return draftNorm(a) == draftNorm(b)
	}
	words := func(s string) []string {
		return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	}
	return slices.Equal(words(a), words(b))
}

func asks(s string) bool { return strings.ContainsAny(s, "?？") }
