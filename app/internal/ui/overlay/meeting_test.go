package overlay

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"tomoru/internal/core"
	"tomoru/internal/core/coretest"
	"tomoru/internal/live"
	"tomoru/internal/prefs"
	"tomoru/internal/ui/kit"
	"tomoru/internal/ui/shared"
	"tomoru/locales"
)

func TestMeetingPanel(t *testing.T) {
	k := coretest.New()
	m := &meeting{o: &Overlay{core: k, nav: &coretest.Nav{}}}
	m.list.FollowEnd = true
	m.list.Key = m.key
	tt := ui.NewTester(m.View, meetingW, 600)
	if !tt.HasText(locales.MeetingEmpty()) {
		t.Errorf("empty: %q", tt.Texts())
	}

	at := time.Date(2026, 12, 18, 10, 2, 0, 0, time.Local)
	k.Running = true
	k.Transcript.Lines = []core.TranscriptLine{
		{Run: 1, Line: live.Line{ID: 1, Src: "では、定例会議を始めます。", Tgt: "那我们开始例会。", Outcome: live.Translated, Start: at}},
		{Run: 1, Line: live.Line{ID: 2, Src: "クラッシュ率は0.3%まで下がりました。", Err: live.ErrBehind, Outcome: live.Skipped, Start: at.Add(time.Minute)}},
		{Run: 2, Line: live.Line{ID: 1, Src: "次のスプリントでは字幕の遅延をさらに減らしたいです。", Tgt: "下个冲刺我们想进一步减少字幕延迟。", Outcome: live.Translated, Start: at.Add(6 * time.Minute)}},
	}
	k.State = live.State{Phase: live.PhaseListening, Pending: "今週中にテストを"}
	tt.Frame()
	tt.Frame()
	for _, want := range []string{"10:02", "那我们开始例会。", locales.TranslationSkipped(), "10:08", "下个冲刺我们想进一步减少字幕延迟。", "今週中にテストを"} {
		if !tt.HasText(want) {
			t.Errorf("no %q in %q", want, tt.Texts())
		}
	}
	if strings.Count(strings.Join(tt.Texts(), "\n"), "10:0") != 2 {
		t.Errorf("a divider for each five minutes, not each line: %q", tt.Texts())
	}
}

func TestMeetingShowsFailureOverLines(t *testing.T) {
	k := coretest.New()
	m := &meeting{o: &Overlay{core: k, nav: &coretest.Nav{}}}
	m.list.FollowEnd = true
	m.list.Key = m.key
	tt := ui.NewTester(m.View, meetingW, 500)
	k.Transcript.Lines = []core.TranscriptLine{{Run: 1, Line: live.Line{ID: 1, Src: "では、始めます。", Tgt: "那我们开始。", Outcome: live.Translated}}}
	k.Err = errors.New("DeepL: quota exceeded")
	tt.Frame()
	tt.Frame()
	want := locales.NoticeRetry(shared.ErrorText(k.Err), kit.ShortcutText(k.Preferences().Shortcut))
	if !tt.HasText(want) || !tt.HasText("那我们开始。") {
		t.Errorf("no failure notice over the lines: %q", tt.Texts())
	}
}

func TestMeetingFollowsNewest(t *testing.T) {
	k := coretest.New()
	m := &meeting{o: &Overlay{core: k, nav: &coretest.Nav{}}}
	m.list.FollowEnd = true
	m.list.Key = m.key
	tt := ui.NewTester(m.View, meetingW, 500)
	for i := range 60 {
		k.Transcript.Lines = append(k.Transcript.Lines, core.TranscriptLine{Run: 1, Line: live.Line{ID: i + 1, Src: "line " + string(rune('A'+i%26)) + string(rune('0'+i/26)), Tgt: "译", Outcome: live.Translated}})
	}
	tt.Frame()
	tt.Frame()
	if tt.HasText("line A0") || !tt.HasText("line H2") {
		t.Errorf("not at the newest: %q", tt.Texts())
	}
	if tt.HasText(locales.NewLines(1)) {
		t.Errorf("new lines while at the newest: %q", tt.Texts())
	}
	m.list.ScrollTo(0, ui.Start)
	tt.Frame()
	k.Transcript.Lines = append(k.Transcript.Lines, core.TranscriptLine{Run: 1, Line: live.Line{ID: 61, Src: "line new", Tgt: "新", Outcome: live.Translated}})
	tt.Frame()
	if !tt.HasText(locales.NewLines(1)) {
		t.Fatalf("scrolled back, no pill for the new line: %q", tt.Texts())
	}
	if err := tt.Click(locales.NewLines(1)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("line new") {
		t.Errorf("the pill did not go to the newest: %q", tt.Texts())
	}
}

func TestMeetingToolbarFitsNarrow(t *testing.T) {
	k := coretest.New()
	m := &meeting{o: &Overlay{core: k, nav: &coretest.Nav{}}}
	tt := ui.NewTester(m.View, meetingMinW, meetingMinH)
	tt.Move(meetingMinW/2, meetingMinH/2)
	tt.Advance(time.Second)
	tt.Frame()
	for _, label := range []string{locales.TextSize(), locales.KeepOnTop(), locales.SubtitleMode(), locales.Settings(), locales.Close()} {
		r, ok := tt.Find(label)
		if !ok || r.X < 0 || r.X+r.W > meetingMinW {
			t.Errorf("%q at %+v (found %v) in a %v wide panel", label, r, ok, meetingMinW)
		}
	}
	if name, _ := tt.Find(shared.CurrentSceneName(k)); name.W < 40 {
		t.Errorf("the scene's name squeezed to %v in a %v wide panel", name.W, meetingMinW)
	}
	if err := tt.Click(locales.TextSize()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	small, _ := tt.Find(locales.SmallerText())
	reset, _ := tt.Find(locales.ResetSize())
	if span := reset.X + reset.W - small.X; span > meetingMinW-40 {
		t.Errorf("the size bubble's controls span %v, too wide for a %v wide panel", span, meetingMinW)
	}
}

func TestMeetingTextSizeAndPin(t *testing.T) {
	k := coretest.New()
	m := &meeting{o: &Overlay{core: k, nav: &coretest.Nav{}}, onTop: true}
	tt := ui.NewTester(m.View, meetingW, 400)
	tt.Move(meetingW/2, 200)
	tt.Advance(time.Second)
	tt.Frame()
	if err := tt.Click(locales.TextSize()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("90%") {
		t.Fatalf("no size bubble: %q", tt.Texts())
	}
	aa, _ := tt.Find(locales.TextSize())
	if small, _ := tt.Find(locales.SmallerText()); small.Y+small.H > aa.Y {
		t.Errorf("the bubble at %+v covers its button at %+v", small, aa)
	}
	for range 2 {
		if err := tt.Click(locales.LargerText()); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	if got := k.Preferences().MeetingText; got != 110 || !tt.HasText("110%") {
		t.Errorf("two steps larger: %v, %q", got, tt.Texts())
	}
	if err := tt.Click(locales.ResetSize()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := k.Preferences().MeetingText; got != prefs.DefaultMeetingText {
		t.Errorf("reset: %v", got)
	}
	if err := tt.Click(locales.KeepOnTop()); err != nil {
		t.Fatal(err)
	}
	if !k.Preferences().MeetingUnpinned {
		t.Error("the pin did not let other windows cover the panel")
	}
}

func TestMeetingCloseStopsUntilNextStart(t *testing.T) {
	k := coretest.New()
	o := &Overlay{core: k, nav: &coretest.Nav{}}
	k.Prefs.Meeting = true
	k.Running = true
	if !o.meetingWanted(k.Preferences()) {
		t.Fatal("no panel in meeting mode")
	}
	o.meetingShut = true
	k.Running = false
	if o.meetingWanted(k.Preferences()) {
		t.Error("the panel came back after closing it")
	}
	if !k.Preferences().Meeting {
		t.Error("closing the panel left meeting mode")
	}
	k.Running = true
	if !o.meetingWanted(k.Preferences()) {
		t.Error("the next start did not bring the panel back")
	}
	o.meetingShut = true
	k.Prefs.Meeting = false
	o.meetingWanted(k.Preferences())
	k.Prefs.Meeting = true
	k.Running = false
	if !o.meetingWanted(k.Preferences()) {
		t.Error("turning meeting mode on again did not show the panel")
	}
}

func TestMeetingResizeSides(t *testing.T) {
	from := mygo.Rectangle{X: 100, Y: 100, Width: 400, Height: 500}
	area := mygo.Rectangle{X: 0, Y: 25, Width: 1000, Height: 700}
	for _, tc := range []struct {
		s    side
		off  mygo.Point
		area mygo.Rectangle
		want mygo.Rectangle
	}{
		{side{1, 1}, mygo.Point{X: 50, Y: 40}, mygo.Rectangle{}, mygo.Rectangle{X: 100, Y: 100, Width: 450, Height: 540}},
		{side{-1, 0}, mygo.Point{X: -30, Y: 99}, mygo.Rectangle{}, mygo.Rectangle{X: 70, Y: 100, Width: 430, Height: 500}},
		{side{0, -1}, mygo.Point{X: 99, Y: 20}, mygo.Rectangle{}, mygo.Rectangle{X: 100, Y: 120, Width: 400, Height: 480}},
		{side{-1, -1}, mygo.Point{X: 300, Y: 400}, mygo.Rectangle{}, mygo.Rectangle{X: 500 - meetingMinW, Y: 600 - meetingMinH, Width: meetingMinW, Height: meetingMinH}},
		{side{1, -1}, mygo.Point{X: -300, Y: -10}, mygo.Rectangle{}, mygo.Rectangle{X: 100, Y: 90, Width: meetingMinW, Height: 510}},
		{side{1, 1}, mygo.Point{X: 900, Y: 900}, area, mygo.Rectangle{X: 100, Y: 100, Width: 900, Height: 625}},
		{side{-1, -1}, mygo.Point{X: -900, Y: -900}, area, mygo.Rectangle{X: 0, Y: 25, Width: 500, Height: 575}},
		{side{0, 1}, mygo.Point{Y: -900}, area, mygo.Rectangle{X: 100, Y: 100, Width: 400, Height: meetingMinH}},
	} {
		if got := resized(from, tc.s, tc.off, tc.area); got != tc.want {
			t.Errorf("%v by %+v in %+v: got %+v, want %+v", tc.s, tc.off, tc.area, got, tc.want)
		}
	}
}

func TestMeetingBoxOpacity(t *testing.T) {
	p := prefs.Default("en")
	p.Style = prefs.StyleBox
	p.BoxOpacity = 17
	if got := meetingShade(p).A; got != 43 {
		t.Errorf("box opacity 17%%: shade alpha %d, want 43", got)
	}
	p.BoxOpacity = 100
	if got := meetingShade(p).A; got != 255 {
		t.Errorf("box opacity 100%%: shade alpha %d, want 255", got)
	}
	p.Style = prefs.StyleImmersive
	p.BoxOpacity = 17
	if got := meetingShade(p).A; got == 43 {
		t.Errorf("immersive shade follows the greyed-out box opacity: %d", got)
	}
}

func TestMeetingGlassOnlyImmersive(t *testing.T) {
	p := prefs.Default("en")
	p.Style = prefs.StyleBox
	if meetingGlass(p) {
		t.Error("box style uses the blurred glass instead of its own box")
	}
	p.Style = prefs.StyleImmersive
	if meetingGlass(p) != hasGlass() {
		t.Errorf("immersive glass: %v, hasGlass %v", meetingGlass(p), hasGlass())
	}
}
