package core

import (
	"testing"

	"tomoru/internal/live"
)

func TestTranscript(t *testing.T) {
	c, f := newCore(t)
	c.Start()
	f.flush(t, 1)
	say := func(s *fakeSession, kind live.LineEventKind, l live.Line) {
		t.Helper()
		s.cfg.OnLine(live.LineEvent{Kind: kind, Line: l})
		f.flush(t, 1)
	}
	srcs := func() []string {
		var out []string
		for _, l := range c.Transcript.Lines {
			out = append(out, l.Src+"/"+l.Tgt)
		}
		return out
	}
	first := f.sessions[0]
	say(first, live.LineCommitted, live.Line{ID: 1, Src: "皆さん、こんばんは。"})
	say(first, live.LineProgress, live.Line{ID: 1, Src: "皆さん、こんばんは。", Tgt: "大家"})
	say(first, live.LineCommitted, live.Line{ID: 2, Src: "今日のボス戦です。"})
	say(first, live.LineCompleted, live.Line{ID: 1, Src: "皆さん、こんばんは。", Tgt: "大家晚上好。", Outcome: live.Translated})
	if got := srcs(); len(got) != 2 || got[0] != "皆さん、こんばんは。/大家晚上好。" || got[1] != "今日のボス戦です。/" {
		t.Fatalf("first session: %q", got)
	}

	c.SetTgt("en")
	f.flush(t, 1)
	second := f.sessions[1]
	say(second, live.LineCommitted, live.Line{ID: 1, Src: "行くぞ！"})
	say(first, live.LineCompleted, live.Line{ID: 2, Src: "今日のボス戦です。", Err: live.ErrBehind, Outcome: live.Skipped})
	got := c.Transcript.Lines
	if len(got) != 3 || got[1].Outcome != live.Skipped || got[2].Src != "行くぞ！" || got[2].Tgt != "" {
		t.Fatalf("restarted while running, not kept apart by session: %+v", got)
	}

	f.pause(t, c)
	if len(c.Transcript.Lines) != 3 {
		t.Fatalf("stopping lost the transcript: %q", srcs())
	}
	c.Start()
	f.flush(t, 1)
	third := f.sessions[len(f.sessions)-1]
	say(third, live.LineCommitted, live.Line{ID: 1, Src: "再開します。"})
	if got := c.Transcript.Lines; len(got) != 4 || got[3].Src != "再開します。" || got[3].Run == got[2].Run {
		t.Fatalf("pausing and going on lost the meeting so far, or mixed up sessions: %q", srcs())
	}
}
