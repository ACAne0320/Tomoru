package overlay

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"tomoru/internal/core/coretest"
	"tomoru/internal/engine"
	"tomoru/internal/live"
	"tomoru/internal/prefs"
	"tomoru/internal/ui/kit"
	"tomoru/internal/ui/shared"
	"tomoru/locales"
)

func TestWindowOverFullScreen(t *testing.T) {
	opts := windowOptions(mygo.Rectangle{Width: 1000, Height: 520}, nil)
	if !opts.DisableFullScreen {
		t.Error("the window may go full screen, so it is no full-screen auxiliary")
	}
	if !opts.AlwaysOnTop {
		t.Error("the window is not always on top, so the subtitles go behind the video")
	}
}

func TestSubtitles(t *testing.T) {
	k := coretest.New()
	o := &Overlay{core: k, nav: &coretest.Nav{}}
	k.Running, k.Updated = true, time.Now()
	k.State = live.State{Phase: live.PhaseListening, Pending: "コメントも", Draft: "评论也", Lines: []live.Line{
		{ID: 1, Src: "みなさん、こんばんは。", Tgt: "大家晚上好。", Outcome: live.Translated},
		{ID: 2, Src: "今日は頑張ります。", Tgt: "今天", Draft: "今天我会努力"},
	}}
	tt := ui.NewTester(o.View, 1400, 900)
	for _, want := range []string{"今日は頑張ります。", "今天我会努力", "コメントも", "评论也"} {
		if !tt.HasText(want) {
			t.Errorf("no %q in %q", want, tt.Texts())
		}
	}
	if tt.HasText("みなさん、こんばんは。") {
		t.Errorf("shows more than two: %q", tt.Texts())
	}
	k.Updated = time.Now().Add(-time.Minute)
	tt.Frame()
	if tt.HasText("コメントも") {
		t.Errorf("still shows %q", tt.Texts())
	}
	k.Prefs.KeepShown = true
	tt.Frame()
	if !tt.HasText("コメントも") {
		t.Errorf("kept: %q", tt.Texts())
	}
}

func TestNotice(t *testing.T) {
	k := coretest.New()
	o := &Overlay{core: k, nav: &coretest.Nav{}}
	k.NoteAt = time.Now()
	k.Prefs.ASR = "apple"
	keys := kit.ShortcutText("Alt+Shift+T")
	tt := ui.NewTester(o.View, 1400, 900)
	tt.Advance(time.Second)
	if !tt.HasText(locales.NoticeReady()) {
		t.Errorf("at launch: %q", tt.Texts())
	}
	k.Start()
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText(locales.StatusPreparing()) || !tt.HasText(shared.Langs("ja", "zh")) {
		t.Errorf("starting: %q", tt.Texts())
	}
	k.UpdatePrefs(func(p *prefs.Prefs) { p.Display = prefs.DisplaySrc })
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText(shared.LangName("ja")) {
		t.Errorf("starting with the original only: %q", tt.Texts())
	}
	k.Stop()
	k.NoteAt = tt.Now()
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText(locales.NoticePaused()) || tt.HasText(locales.NoticeQuiet(30)) {
		t.Errorf("paused: %q", tt.Texts())
	}
	k.QuietFor, k.NoteAt = 30*time.Minute, tt.Now()
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText(locales.NoticePaused()) || !tt.HasText(locales.NoticeQuiet(30)) {
		t.Errorf("paused when quiet: %q", tt.Texts())
	}
	k.QuietFor = 0
	k.UpdatePrefs(func(p *prefs.Prefs) { p.Display = prefs.DisplayBoth })
	k.Err = &engine.Error{Code: "no-permission"}
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText(locales.NoticeRetry(locales.StatusNoPermission(), keys)) {
		t.Errorf("after an error: %q", tt.Texts())
	}
	k.Err, k.Running = nil, true
	k.State = live.State{Phase: live.PhaseListening, Slow: true}
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText(locales.NoticeSlowNetwork()) {
		t.Errorf("slow: %q", tt.Texts())
	}
}

func TestNoticeAtRest(t *testing.T) {
	k := coretest.New()
	o := &Overlay{core: k, nav: &coretest.Nav{}, area: mygo.Rectangle{Width: 1000, Height: 520}}
	k.NoteAt = time.Now()
	tt := ui.NewTester(o.View, 1000, 600)
	tt.Advance(3900 * time.Millisecond)
	if !tt.HasText(locales.NoticeReady()) || tt.FramePending() {
		t.Errorf("ready, its eyes still: %q, a frame pending %v", tt.Texts(), tt.FramePending())
	}

	k.Running, k.Started = true, true
	k.State = live.State{Phase: live.PhaseListening, Voice: true}
	k.NoteAt = tt.Now()
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText(locales.NoticeListening()) || !tt.FramePending() {
		t.Errorf("listening to a voice: %q, a frame pending %v", tt.Texts(), tt.FramePending())
	}
	tt.Advance(4 * time.Second)
	if tt.HasText(locales.NoticeListening()) || tt.FramePending() {
		t.Errorf("listening, after a while: %q, a frame pending %v", tt.Texts(), tt.FramePending())
	}

	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	k.NoteAt = tt.Now()
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText(locales.NoticeListening()) || tt.FramePending() {
		t.Errorf("listening to a voice with Reduce Motion: %q, a frame pending %v", tt.Texts(), tt.FramePending())
	}
}

func TestPausedNotice(t *testing.T) {
	k := coretest.New()
	o := &Overlay{core: k, nav: &coretest.Nav{}, area: mygo.Rectangle{Width: 1400, Height: 820}}
	k.Prefs.ASR = "apple"
	k.Start()
	k.Updated = time.Now()
	k.State = live.State{Phase: live.PhaseListening, Lines: []live.Line{{ID: 1, Src: "Hello there.", Tgt: "你好。", Outcome: live.Translated}}}
	tt := ui.NewTester(o.View, 1400, 900)
	o.hover = true
	tt.Frame()
	tt.Advance(time.Second)
	if err := tt.Click(shared.PauseText(k.Prefs)); err != nil {
		t.Fatal(err)
	}
	o.hover = false
	tt.Frame()
	tt.Advance(time.Second)
	if k.Running || !tt.HasText(locales.NoticePaused()) {
		t.Errorf("paused from the toolbar: running %v, %q", k.Running, tt.Texts())
	}
	tt.Advance(4 * time.Second)
	if tt.HasText(locales.NoticePaused()) || o.grabbable.Load() {
		t.Errorf("paused a while ago: %q, takes the pointer %v", tt.Texts(), o.grabbable.Load())
	}
}

func TestResize(t *testing.T) {
	k := coretest.New()
	o := &Overlay{core: k, nav: &coretest.Nav{}, area: mygo.Rectangle{Width: 1000, Height: 520}}
	k.Running, k.Updated = true, time.Now()
	k.State = live.State{Phase: live.PhaseListening, Lines: []live.Line{{ID: 1, Src: "Hello there.", Tgt: "你好。", Outcome: live.Translated}}}
	tt := ui.NewTester(o.View, 1000, 600)
	o.hover = true
	tt.Frame()
	w0 := k.Prefs.AreaW
	b := o.block
	x, y := b.X+b.W-7, b.Y+b.H-20
	tt.Press(x, y)
	tt.Move(x+40, y)
	tt.Frame()
	if want := w0 + .08; math.Abs(k.Prefs.AreaW-want) > .005 {
		t.Errorf("40 off the handle: width %.3f, not %.3f", k.Prefs.AreaW, want)
	}
	tt.Release(x+40, y)
	tt.Move(x+80, y)
	tt.Frame()
	if want := w0 + .08; math.Abs(k.Prefs.AreaW-want) > .005 {
		t.Errorf("let go: width %.3f, not %.3f", k.Prefs.AreaW, want)
	}
}

func TestMoveTakesText(t *testing.T) {
	k := coretest.New()
	area := mygo.Rectangle{Width: 1400, Height: 820}
	o := &Overlay{core: k, nav: &coretest.Nav{}, area: area, display: mygo.Display{Bounds: area, WorkArea: area}}
	k.Running, k.Updated = true, time.Now()
	k.State = live.State{Phase: live.PhaseListening, Lines: []live.Line{
		{ID: 1, Src: "みなさん、こんばんは。", Tgt: "大家晚上好。", Outcome: live.Translated},
		{ID: 2, Src: "今日は頑張ります。", Tgt: "今天我会努力。", Outcome: live.Translated},
	}}
	o.hover = true
	tt := ui.NewTester(o.View, 1400, 900)
	tt.Advance(time.Second)
	older, _ := tt.Find("大家晚上好。")
	newest, _ := tt.Find("今天我会努力。")
	k.Prefs.Bottom = o.blockBottom() - 120
	tt.Frame()
	for s, was := range map[string]ui.Rect{"大家晚上好。": older, "今天我会努力。": newest} {
		if r, _ := tt.Find(s); r.Y != was.Y-120 {
			t.Errorf("%q at %.0f, not %.0f with the block", s, r.Y, was.Y-120)
		}
	}
}

func TestToolbarLine(t *testing.T) {
	k := coretest.New()
	area := mygo.Rectangle{Width: 1400, Height: 820}
	o := &Overlay{core: k, nav: &coretest.Nav{}, area: area, display: mygo.Display{Bounds: area, WorkArea: area}}
	o.hover = true
	tt := ui.NewTester(o.View, 1400, 900)
	tt.Advance(time.Second)
	name, _ := tt.Find(shared.CurrentSceneName(k))
	langs, ok := tt.Find(shared.LangsOf(k.Preferences()))
	if !ok || name.Y != langs.Y || name.H != langs.H {
		t.Errorf("the name at %+v, its languages at %+v (found %v)", name, langs, ok)
	}
}

func TestDisplays(t *testing.T) {
	built := mygo.Display{ID: 1, Label: "Built-in", Primary: true,
		Bounds: mygo.Rectangle{Width: 1470, Height: 956}, WorkArea: mygo.Rectangle{Y: 33, Width: 1470, Height: 831}}
	dell := mygo.Display{ID: 5, Label: "DELL U2720Q",
		Bounds: mygo.Rectangle{X: -320, Y: -1080, Width: 1920, Height: 1080}, WorkArea: mygo.Rectangle{X: -320, Y: -1080, Width: 1920, Height: 1050}}
	ds := []mygo.Display{built, dell}
	for name, want := range map[string]int64{"": 1, "DELL U2720Q": 5, "LG UltraFine": 1} {
		if d := displayNamed(ds, name); d.ID != want {
			t.Errorf("%q: display %d, not %d", name, d.ID, want)
		}
	}
	if screenName(built) != "" || screenName(dell) != "DELL U2720Q" {
		t.Errorf("names %q, %q", screenName(built), screenName(dell))
	}

	k := coretest.New()
	o := &Overlay{core: k, nav: &coretest.Nav{}}
	o.moveTo(dell)
	k.Prefs.Bottom = 900
	if got := o.blockBottom(); got != -180 {
		t.Errorf("900 down from the top of a display above: at %d, not -180", got)
	}
	o.moveTo(built)
	if got := o.blockBottom(); got != 864 {
		t.Errorf("below the work area: at %d, not its bottom, 864", got)
	}
}

func TestSceneMenu(t *testing.T) {
	k := coretest.New()
	nav := &coretest.Nav{}
	o := &Overlay{core: k, nav: nav, area: mygo.Rectangle{Width: 1000, Height: 520}}
	id := k.AddScene("Vtube")
	k.SetScene(id)
	k.SetSrc("en")
	k.SetScene("")
	k.Running, k.Updated = true, time.Now()
	tt := ui.NewTester(o.View, 1000, 600)
	o.hover = true
	tt.Frame()
	tt.Advance(time.Second)
	open := func() {
		t.Helper()
		if err := tt.Click(locales.Scene() + ": " + shared.SceneName(*k.Scene())); err != nil {
			t.Fatalf("%v: %q", err, tt.Texts())
		}
	}
	open()
	if err := tt.ChooseMenuItem("Vtube"); err != nil {
		t.Fatalf("%v: %q", err, tt.Menu())
	}
	if k.Prefs.Scene != id || k.Prefs.Src != "en" {
		t.Errorf("scene %q, from %q", k.Prefs.Scene, k.Prefs.Src)
	}
	open()
	if err := tt.ChooseMenuItem(locales.SpokenLanguage(), shared.LangName("ja")); err != nil {
		t.Fatalf("%v: %q", err, tt.Menu())
	}
	if sc, _ := k.SceneByID(id); k.Prefs.Src != "ja" || sc.Src != "ja" {
		t.Errorf("spoken %q, the scene keeps %q", k.Prefs.Src, sc.Src)
	}
	open()
	o.hover = false
	tt.Frame()
	tt.Advance(time.Second)
	if err := tt.ChooseMenuItem(locales.ManageScenes() + "…"); err != nil {
		t.Fatalf("%v: %q", err, tt.Menu())
	}
	if len(nav.Went) == 0 || nav.Went[len(nav.Went)-1] != "settings scenes" {
		t.Errorf("went %q", nav.Went)
	}
	tt.Frame()
	before := len(k.SceneList())
	o.hover = true
	tt.Frame()
	tt.Advance(time.Second)
	if err := tt.Click(locales.Scene() + ": " + shared.SceneName(*k.Scene())); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(locales.NewScene() + "…"); err != nil {
		t.Fatalf("%v: %q", err, tt.Menu())
	}
	if len(k.SceneList()) != before+1 || k.Prefs.Scene != k.SceneList()[before].ID || nav.Went[len(nav.Went)-1] != "settings scenes" {
		t.Errorf("scenes %d, in use %q, went %q", len(k.SceneList()), k.Prefs.Scene, nav.Went)
	}
}

func TestUnlock(t *testing.T) {
	k := coretest.New()
	o := &Overlay{core: k, nav: &coretest.Nav{}, area: mygo.Rectangle{Width: 1000, Height: 520}}
	k.Running, k.Updated = true, time.Now()
	k.State = live.State{Phase: live.PhaseListening, Lines: []live.Line{{ID: 1, Src: "Hello there.", Tgt: "你好。", Outcome: live.Translated}}}
	k.Prefs.Locked = true
	tt := ui.NewTester(o.View, 1000, 600)
	o.hover = true
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.Find(locales.UnlockSubtitles()); ok || tt.HasText(locales.DragHint()) || o.lock.W != 0 {
		t.Fatalf("locked, not rested on: %q, lock %v", tt.Texts(), o.lock)
	}
	o.showingUnlock = true
	tt.Frame()
	tt.Advance(time.Second)
	r, ok := tt.Find(locales.UnlockSubtitles())
	if !ok || o.lock.W == 0 || o.lock.W > 60 || r.X < o.lock.X || r.X+r.W > o.lock.X+o.lock.W {
		t.Fatalf("the lock %v, at %v", o.lock, r)
	}
	if o.lock.Y < o.block.Y || o.lock.Y+o.lock.H > o.block.Y+o.block.H {
		t.Errorf("the lock %v, out of the block %v the pointer keeps it shown in", o.lock, o.block)
	}
	if _, ok := tt.Find(locales.LockTooltip()); ok {
		t.Errorf("the toolbar shows, locked")
	}
	lock := o.lock
	k.State.Lines = append(k.State.Lines,
		live.Line{ID: 2, Src: "It is a long sentence that goes on.", Tgt: "这是一句很长、还在继续的话。", Outcome: live.Translated},
		live.Line{ID: 3, Src: strings.Repeat("And it goes on and on, ", 6) + "the end.", Tgt: "还有一句。", Outcome: live.Translated})
	for range 5 {
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
	}
	if !tt.HasText("还有一句。") || o.lock != lock {
		t.Errorf("more subtitles: the lock %v moved from %v, %q", o.lock, lock, tt.Texts())
	}
}

func TestInputRegion(t *testing.T) {
	o := &Overlay{block: ui.Rect{X: 10.4, Y: 20.6, W: 100.2, H: 50}, lock: ui.Rect{X: 50, Y: 0, W: 28, H: 28}}
	if got := inputRegion(true, false, o); len(got) != 1 || got[0] != (mygo.Rectangle{X: 10, Y: 20, Width: 101, Height: 51}) {
		t.Errorf("hovered: %v", got)
	}
	if got := inputRegion(false, true, o); len(got) != 1 || got[0] != (mygo.Rectangle{X: 50, Y: 0, Width: 28, Height: 28}) {
		t.Errorf("the lock: %v", got)
	}
	if got := inputRegion(false, false, o); got == nil || len(got) != 0 {
		t.Errorf("none takes it, not all: %v", got)
	}
}

func TestParks(t *testing.T) {
	if !windowOptions(mygo.Rectangle{Width: 1000, Height: 520}, nil).IgnoreMouseEvents {
		t.Error("the window takes the mouse before anything shows to grab")
	}
	for _, c := range []struct {
		grabbable, hover, peek, parks bool
	}{
		{false, false, false, true},
		{true, false, false, false},
		{false, true, false, false},
		{false, false, true, false},
		{true, true, false, false},
	} {
		if got := parks(c.grabbable, c.hover, c.peek); got != c.parks {
			t.Errorf("grabbable %v, hovered %v, the lock shown %v: parks %v", c.grabbable, c.hover, c.peek, got)
		}
	}
}

func TestWakesWatcher(t *testing.T) {
	k := coretest.New()
	o := &Overlay{core: k, nav: &coretest.Nav{}, woken: make(chan struct{}, 1)}
	tt := ui.NewTester(o.View, 1400, 900)
	if len(o.woken) != 0 {
		t.Fatal("woken with nothing to grab")
	}
	k.Running, k.Updated = true, time.Now()
	k.State = live.State{Phase: live.PhaseListening, Lines: []live.Line{{ID: 1, Src: "Hello there.", Tgt: "你好。", Outcome: live.Translated}}}
	tt.Frame()
	if len(o.woken) != 1 {
		t.Fatal("subtitles appeared, the watcher not woken")
	}
	<-o.woken
	tt.Frame()
	if len(o.woken) != 0 {
		t.Error("woken again while the same subtitles show")
	}
	for range 2 {
		k.Updated = time.Now().Add(-time.Minute)
		tt.Frame()
		k.Updated = time.Now()
		tt.Frame()
	}
	if len(o.woken) != 1 {
		t.Errorf("%d wakes waiting, not one", len(o.woken))
	}
}

func TestFitsDrawing(t *testing.T) {
	area := mygo.Rectangle{X: -320, Y: 33, Width: 1470, Height: 831}
	o := &Overlay{area: area}
	got := o.around(ui.Rect{X: 300, Y: 700, W: 900, H: 140})
	if got.X != area.X+300-fitMargin || got.Width != 900+2*fitMargin {
		t.Errorf("columns %d to %d, not the column's with a margin", got.X, got.X+got.Width)
	}
	if top := got.Y; top > 700-fitMargin || top <= 700-fitMargin-fitStep || got.Height%fitStep != 0 {
		t.Errorf("top at %d, height %d: not a step above the drawing's", top, got.Height)
	}
	if bottom := got.Y + got.Height; bottom != 840+fitMargin {
		t.Errorf("bottom at %d, not under the block's 840", bottom)
	}
	tall := o.around(ui.Rect{X: -100, Y: -400, W: 2000, H: 1500})
	if whole := o.whole(); tall != whole {
		t.Errorf("many sentences: %+v, not the canvas %+v", tall, whole)
	}
	o.waylandWindow = true
	if got := o.around(ui.Rect{X: 300, Y: 700, W: 900, H: 140}); got != o.whole() {
		t.Errorf("a Wayland window: %+v, not the canvas %+v", got, o.whole())
	}
}

func TestHoverHeld(t *testing.T) {
	for _, c := range []struct {
		waylandWindow bool
		sinceMoved    time.Duration
		held          bool
	}{
		{false, time.Second, true},
		{false, 4 * time.Second, false},
		{true, time.Minute, true},
	} {
		if got := hoverHeld(c.waylandWindow, c.sinceMoved); got != c.held {
			t.Errorf("Wayland window %v, still for %v: held %v", c.waylandWindow, c.sinceMoved, got)
		}
	}
}

func TestFourthSentenceRollsSmoothlyWithWindowFit(t *testing.T) {
	if !fitsWindow {
		t.Skip("window fitting is disabled on this platform")
	}
	k := coretest.New()
	k.Prefs.Shown = 3
	area := mygo.Rectangle{X: 0, Y: 33, Width: 1470, Height: 831}
	o := &Overlay{core: k, nav: &coretest.Nav{}, area: area, display: mygo.Display{Bounds: area, WorkArea: area}}
	k.Running, k.Updated = true, time.Now()
	k.State = live.State{Phase: live.PhaseListening, Lines: []live.Line{
		{ID: 1, Src: "First line.", Tgt: "第一句译文。", Outcome: live.Translated},
		{ID: 2, Src: "Second line.", Tgt: "第二句译文。", Outcome: live.Translated},
		{ID: 3, Src: "Third line.", Tgt: "第三句正在翻译", Outcome: live.Translating},
	}}

	var wantFrame mygo.Rectangle
	o.onPlace = func(p placement) {
		if !p.hidden {
			wantFrame = p.frame
		}
	}
	var tt *ui.Tester
	applyFit := func() int {
		resizes := 0
		for range 4 {
			if wantFrame.Width > 0 && wantFrame != o.frame {
				o.frame, o.fitted = wantFrame, true
				tt.SetSize(wantFrame.Width, wantFrame.Height)
				resizes++
			}
			tt.Frame()
		}
		return resizes
	}
	tt = ui.NewTester(o.View, 1470, 900)

	applyFit()
	tt.Advance(time.Second)
	applyFit()

	rBefore, ok := tt.Find("第三句正在翻译")
	if !ok {
		t.Fatalf("missing third line before roll: %q", tt.Texts())
	}
	beforeScreenY := float32(o.frame.Y) + rBefore.Y

	k.Updated = tt.Now()
	k.State.Pending = "Fourth line."
	k.State.PendingLang = "en"
	tt.Frame()
	if n := applyFit(); n != 0 {
		t.Fatalf("4th sentence triggered %d window resizes on entry (frame=%+v want=%+v)", n, o.frame, wantFrame)
	}

	tt.Advance(110 * time.Millisecond)
	if n := applyFit(); n != 0 {
		t.Fatalf("4th sentence triggered %d window resizes mid-roll (frame=%+v want=%+v)", n, o.frame, wantFrame)
	}
	rMid, ok := tt.Find("第三句正在翻译")
	if !ok {
		t.Fatalf("missing third line mid-roll: %q", tt.Texts())
	}
	midScreenY := float32(o.frame.Y) + rMid.Y

	tt.Advance(time.Second)
	applyFit()
	rAfter, ok := tt.Find("第三句正在翻译")
	if !ok {
		t.Fatalf("missing third line after roll: %q", tt.Texts())
	}
	afterScreenY := float32(o.frame.Y) + rAfter.Y

	if afterScreenY >= beforeScreenY-30 {
		t.Fatalf("third line did not roll up: before=%.1f after=%.1f", beforeScreenY, afterScreenY)
	}
	if midScreenY <= afterScreenY+8 || midScreenY >= beforeScreenY-4 {
		t.Errorf("third line snapped instead of rolling smoothly at 110ms: before=%.1f mid=%.1f after=%.1f", beforeScreenY, midScreenY, afterScreenY)
	}
}

func TestSingleEntryWithMaxShownStaysCompact(t *testing.T) {
	if !fitsWindow {
		t.Skip("window fitting is disabled on this platform")
	}
	k := coretest.New()
	k.Prefs.Shown = prefs.MaxShown
	area := mygo.Rectangle{X: 0, Y: 33, Width: 1470, Height: 831}
	o := &Overlay{core: k, nav: &coretest.Nav{}, area: area, display: mygo.Display{Bounds: area, WorkArea: area}}
	k.Running, k.Updated = true, time.Now()
	k.State = live.State{Phase: live.PhaseListening, Lines: []live.Line{
		{ID: 1, Src: "Short line.", Tgt: "简短的一句。", Outcome: live.Translated},
	}}
	var placed mygo.Rectangle
	o.onPlace = func(p placement) { placed = p.frame }
	tt := ui.NewTester(o.View, 1470, 900)
	tt.Advance(time.Second)
	tt.Frame()
	if placed.Height == 0 || placed.Height > 360 {
		t.Fatalf("single entry with MaxShown=%v produced oversized window: %+v", prefs.MaxShown, placed)
	}
}

func TestMoveAheadDuringDeferredShrink(t *testing.T) {
	k := coretest.New()
	area := mygo.Rectangle{X: 0, Y: 33, Width: 1470, Height: 831}
	o := &Overlay{
		core:    k,
		area:    area,
		display: mygo.Display{Bounds: area, WorkArea: area},
		fit: fit{
			fitted: true,
			reach:  span{top: -150, bottom: 0, set: true},
		},
	}
	p := k.Preferences()
	base := o.around(ui.Rect{X: float32(p.AreaX-p.AreaW/2) * float32(area.Width), Y: float32(o.blockBottom()) - 150, W: float32(p.AreaW) * float32(area.Width), H: 150})
	o.frame = mygo.Rectangle{X: base.X, Y: base.Y - 80, Width: base.Width, Height: base.Height + 80}

	p.AreaX += .1
	k.Prefs.Bottom = o.blockBottom() - 60
	p.Bottom = k.Prefs.Bottom
	got, ok := o.aheadFrame(p)
	if !ok {
		t.Fatalf("moveAhead skipped during deferred shrink: frame=%+v base=%+v", o.frame, base)
	}
	if got.Height != o.frame.Height || got.X <= o.frame.X || got.Y >= o.frame.Y {
		t.Fatalf("unexpected pre-move frame: got=%+v from=%+v", got, o.frame)
	}
}

func TestStabilizedFrameShrinkCooldown(t *testing.T) {
	area := mygo.Rectangle{X: 0, Y: 33, Width: 1470, Height: 831}
	o := &Overlay{area: area}
	tall := mygo.Rectangle{X: 200, Y: 400, Width: 900, Height: 400}
	short := mygo.Rectangle{X: 200, Y: 480, Width: 900, Height: 320}
	o.frame, o.fitted = tall, true

	t0 := time.Unix(100, 0)
	var got mygo.Rectangle
	ui.NewTester(func(c *ui.Context) {
		got = o.stabilizedFrame(c, t0, short, 520, true)
	}, 100, 100)
	if got != tall {
		t.Fatalf("shrank while rolling: got %+v, want %+v", got, tall)
	}

	now := t0
	tt := ui.NewTester(func(c *ui.Context) {
		got = o.stabilizedFrame(c, now, short, 520, false)
	}, 100, 100)
	if got != tall {
		t.Fatalf("shrank before cooldown elapsed: got %+v, want %+v", got, tall)
	}

	now = t0.Add(fitShrinkDelay)
	tt.Frame()
	if got != short {
		t.Fatalf("did not shrink after cooldown: got %+v, want %+v", got, short)
	}
}

func TestHiddenInMeetingMode(t *testing.T) {
	k := coretest.New()
	o := &Overlay{core: k, nav: &coretest.Nav{}}
	k.Prefs.Meeting = true
	k.Running, k.Updated, k.NoteAt = true, time.Now(), time.Now()
	k.State = live.State{Phase: live.PhaseListening, Pending: "コメントも", Lines: []live.Line{
		{ID: 1, Src: "みなさん、こんばんは。", Tgt: "大家晚上好。", Outcome: live.Translated},
	}}
	o.sampleUntil = time.Now().Add(time.Minute)
	tt := ui.NewTester(o.View, 1400, 900)
	if tt.HasText("大家晚上好。") || tt.HasText("コメントも") || tt.HasText(locales.NoticeListening()) || o.grabbable.Load() {
		t.Errorf("shows in meeting mode: %q", tt.Texts())
	}
	k.Prefs.Meeting = false
	tt.Frame()
	if !tt.HasText("大家晚上好。") {
		t.Errorf("back from meeting mode: %q", tt.Texts())
	}
}

func TestCopyFromSubtitles(t *testing.T) {
	k := coretest.New()
	area := mygo.Rectangle{Width: 1400, Height: 820}
	o := &Overlay{core: k, nav: &coretest.Nav{}, area: area, display: mygo.Display{Bounds: area, WorkArea: area}}
	k.Running, k.Updated = true, time.Now()
	k.State = live.State{Phase: live.PhaseListening, Lines: []live.Line{{ID: 1, Src: "Hello there.", Tgt: "你好。", Outcome: live.Translated}}}
	o.hover = true
	tt := ui.NewTester(o.View, 1400, 900)
	tt.Advance(time.Second)
	tt.Frame()
	if _, ok := tt.Find(locales.CopySource()); ok {
		t.Fatal("the copy button shows without hovering the original")
	}
	src, _ := tt.Find("Hello there.")
	tt.Move(src.X+src.W/2, src.Y+src.H/2)
	tt.Frame()
	if err := tt.Click(locales.CopySource()); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "Hello there." {
		t.Errorf("copied %q, want the original", got)
	}
	tgt, _ := tt.Find("你好。")
	tt.Move(tgt.X+tgt.W/2, tgt.Y+tgt.H/2)
	tt.Frame()
	if err := tt.Click(locales.CopyTranslation()); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "你好。" {
		t.Errorf("copied %q, want the translation", got)
	}
}
