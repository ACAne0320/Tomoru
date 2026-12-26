package subtitle

import (
	"context"
	"errors"
	"fmt"
	"image"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"tomoru/internal/live"
	"tomoru/internal/prefs"
	"tomoru/internal/translate"
	"tomoru/locales"
)

func TestVisible(t *testing.T) {
	p := prefs.Default("zh-Hans")
	st := live.State{Pending: "コメントも", Draft: "评论也", Lines: []live.Line{
		{ID: 1, Src: "a", Tgt: "A", Outcome: live.Translated},
		{ID: 2, Src: "b", Tgt: "B", Draft: "B draft"},
		{ID: 3, Src: "c", Err: errors.New("x"), Outcome: live.Failed},
	}}
	p.Shown = 3
	got := Visible(st, 0, p)
	if len(got) != 3 {
		t.Fatalf("%+v", got)
	}
	if got[0].Tgt != "B draft" || got[0].TgtKind != TgtDraft {
		t.Errorf("a translation streaming in shows the draft: %+v", got[0])
	}
	if got[1].Tgt != locales.TranslationFailed() || !got[1].DimTgt() || got[1].TgtKind != TgtNote {
		t.Errorf("a failed line says why, in the app's language: %+v", got[1])
	}
	if got[0].TgtKind == TgtNote || got[2].TgtKind == TgtNote {
		t.Errorf("translations are not notes: %+v", got)
	}
	if !got[2].Pending || got[2].Key != LineKey(4) || got[2].Tgt != "评论也" {
		t.Errorf("the pending sentence: %+v", got[2])
	}

	if got := Visible(live.State{Lines: []live.Line{{ID: 1, Src: "a", Tgt: "A"}, {ID: 2, Src: "b", Tgt: "B", Outcome: live.Translated}}}, 0, p); !got[0].Grows || got[1].Grows {
		t.Errorf("only a translation still streaming in grows: %+v", got)
	}

	if got := Visible(st, 3, p); len(got) != 2 || got[0].Src != "c" {
		t.Errorf("since 3: %+v", got)
	}

	p.Shown = 1
	st.Draft = ""
	if got := Visible(st, 0, p); len(got) != 1 || got[0].Src != "コメントも" || !got[0].DimTgt() {
		t.Errorf("one at a time: %+v", got)
	}

	p.Shown, p.Display = 3, prefs.DisplayTgt
	if got := Visible(live.State{Pending: "x", Lines: []live.Line{{ID: 1, Src: "a"}}}, 0, p); len(got) != 0 {
		t.Errorf("translation only: %+v", got)
	}

	p.Display = prefs.DisplaySrc
	st.Draft = "评论也"
	got = Visible(st, 0, p)
	if len(got) != 3 || got[0].Src != "b" || got[2].Src != "コメントも" || !got[2].Pending {
		t.Fatalf("the original only: %+v", got)
	}
	for _, e := range got {
		if e.Tgt != "" || e.TgtKind == TgtDraft || e.DimTgt() || e.Swaps {
			t.Errorf("the original only: %+v", e)
		}
	}
	p.Shown = 1
	if got := Visible(st, 0, p); len(got) != 1 || got[0].Src != "コメントも" || got[0].Tgt != "" {
		t.Errorf("the original only, one at a time: %+v", got)
	}
}

func TestOriginalOnly(t *testing.T) {
	p := prefs.Default("en")
	p.Display = prefs.DisplaySrc
	tt := ui.NewTester(func(c *ui.Context) {
		Draw(c, []Entry{{Key: LineKey(1), Src: "こんばんは", Tgt: "晚上好"}}, p, 1, 600, NoBlock)
	}, 640, 300)
	if _, ok := tt.Find("こんばんは"); !ok || tt.HasText("晚上好") {
		t.Errorf("texts %q", tt.Texts())
	}
	both := p
	both.Display = prefs.DisplayBoth
	if h, all := SlotHeight(p, 1, false), SlotHeight(both, 1, false); h <= 0 || h >= all {
		t.Errorf("slot %v, with the translation %v", h, all)
	}
}

func TestAsSaid(t *testing.T) {
	p := prefs.Default("zh-Hans")
	p.Src, p.Shown = "auto", 3
	st := live.State{Pending: "我们BLG", PendingLang: "zh", Lines: []live.Line{
		{ID: 1, Src: "Hello.", Lang: "en", Tgt: "你好。", Outcome: live.Translated},
		{ID: 2, Src: "我们BLG就是最强的。", Lang: "zh", AsSaid: true, Outcome: live.Untranslated},
	}}
	got := Visible(st, 0, p)
	if len(got) != 3 || got[0].Src != "Hello." || got[0].Lang != "en" {
		t.Fatalf("%+v", got)
	}
	if got[1].Src != "" || got[1].Tgt != "我们BLG就是最强的。" || got[1].DimTgt() || got[1].TgtKind == TgtNote {
		t.Errorf("said in the language translated into: %+v", got[1])
	}
	if got[2].Src != "" || got[2].Tgt != "我们BLG" || !got[2].Pending {
		t.Errorf("being said in it: %+v", got[2])
	}
	p.Display = prefs.DisplayTgt
	if got := Visible(st, 0, p); len(got) != 3 {
		t.Errorf("the translation alone: %+v", got)
	}
	p.Display = prefs.DisplaySrc
	if got := Visible(st, 0, p); len(got) != 3 || got[1].Src != "我们BLG就是最强的。" || got[1].Tgt != "" || got[2].Src != "我们BLG" {
		t.Errorf("the original alone: %+v", got)
	}
}

func TestFailure(t *testing.T) {
	replies := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		code, _ := strconv.Atoi(strings.Split(r.URL.Path, "/")[1])
		http.Error(w, "no", code)
	}))
	defer replies.Close()
	status := func(code int) string { return fmt.Sprintf("%s/%d", replies.URL, code) }
	answer := make(chan struct{})
	hang := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-answer }))
	defer hang.Close()
	defer close(answer)
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	translated := func(url string) error {
		_, err := (&translate.Endpoint{URL: url, Timeout: 50 * time.Millisecond}).Translate(context.Background(), translate.Request{Src: "ja", Tgt: "zh", Text: "はい"}, nil)
		return err
	}
	for _, c := range []struct {
		name string
		err  error
		want string
	}{
		{"behind", live.ErrBehind, locales.TranslationSkipped()},
		{"401", translated(status(http.StatusUnauthorized)), locales.TranslationKeyRefused()},
		{"403", translated(status(http.StatusForbidden)), locales.TranslationKeyRefused()},
		{"402", translated(status(http.StatusPaymentRequired)), locales.TranslationLimited()},
		{"429", translated(status(http.StatusTooManyRequests)), locales.TranslationLimited()},
		{"refused", translated(closed.URL), locales.TranslationUnreachable()},
		{"timeout", translated(hang.URL), locales.TranslationTimedOut()},
		{"stalled", translate.ErrStalled, locales.TranslationStalled()},
		{"deadline", fmt.Errorf("decode: %w", context.DeadlineExceeded), locales.TranslationTimedOut()},
		{"500", translated(status(http.StatusInternalServerError)), locales.TranslationHTTPStatus(http.StatusInternalServerError)},
		{"bad URL", translated("ftp://example.com"), locales.TranslationFailed()},
		{"empty", translate.ErrEmpty, locales.TranslationEmpty()},
		{"thinking", translate.ErrOnlyThinking, locales.TranslationOnlyThinking()},
		{"canceled", context.Canceled, locales.TranslationFailed()},
	} {
		if got := Failure(c.err); got != c.want {
			t.Errorf("%s (%v): %q, want %q", c.name, c.err, got, c.want)
		}
	}
}

func TestOrder(t *testing.T) {
	for _, tgtFirst := range []bool{false, true} {
		p := prefs.Default("en")
		p.TgtFirst = tgtFirst
		tt := ui.NewTester(func(c *ui.Context) {
			Draw(c, []Entry{{Key: LineKey(1), Src: "こんばんは", Tgt: "晚上好"}}, p, 1, 600, NoBlock)
		}, 640, 300)
		src, ok1 := tt.Find("こんばんは")
		tgt, ok2 := tt.Find("晚上好")
		if !ok1 || !ok2 || (tgt.Y < src.Y) != tgtFirst {
			t.Errorf("tgtFirst %v: source at %v, translation at %v", tgtFirst, src.Y, tgt.Y)
		}
	}
}

func TestOpacity(t *testing.T) {
	draw := func(text, box float64) (ink, beside uint8) {
		p := prefs.Default("en")
		p.Display, p.Style, p.Edge, p.SrcColor = prefs.DisplaySrc, 0, 0, "#ff0000"
		p.TextOpacity, p.BoxOpacity = text, box
		tt := ui.NewTester(func(c *ui.Context) {
			Draw(c, []Entry{{Key: LineKey(1), Src: "こんばんは", Pending: true}}, p, 1, 600, NoBlock)
		}, 640, 300)
		tt.Advance(time.Second)
		tt.Frame()
		r, ok := tt.Find("こんばんは")
		if !ok {
			t.Fatalf("texts %q", tt.Texts())
		}
		img := tt.Image()
		var g uint8
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if px := img.RGBAAt(x, y); px.R > ink {
					ink, g = px.R, px.G
				}
			}
		}
		if box == 100 && g > ink/4 {
			t.Errorf("text %v: not in the original's color: red %d, green %d", text, ink, g)
		}
		return ink, img.RGBAAt(int(r.X)-6, int(r.Y+r.H/2)).G
	}
	full, black := draw(100, 100)
	half, _ := draw(50, 100)
	_, white := draw(100, 0)
	if full < 190 || full > 220 {
		t.Errorf("pending text at %d, want about .8 of 255", full)
	}
	if d := int(half) - int(full)/2; d < -12 || d > 12 {
		t.Errorf("half opacity at %d, full at %d", half, full)
	}
	if black > 5 || white < 250 {
		t.Errorf("beside the text, an opaque box %d, none %d", black, white)
	}
}

func TestBalance(t *testing.T) {
	const zh = "既然你已经决定独自去北方的雪原找她，那就带上这把剑吧，它一定会保护你的。"
	width := float32(.62*1512 - 24)
	draw := func(style prefs.Style, e Entry) (lines [2]int, r ui.Rect, img *image.RGBA) {
		p := prefs.Default("zh-Hans")
		p.Style = style
		e.Key, e.Src = LineKey(1), "Take this sword."
		tt := ui.NewTester(func(c *ui.Context) { Draw(c, []Entry{e}, p, 1, width, NoBlock) }, int(width)+24, 400)
		tt.Advance(time.Second)
		tt.Frame()
		r, ok := tt.Find(zh)
		if !ok {
			t.Fatalf("texts %q", tt.Texts())
		}
		img = tt.Image()
		for i := range lines {
			left, right := int(r.X+r.W), 0
			for y := int(r.Y + r.H*float32(i)/2); y < int(r.Y+r.H*float32(i+1)/2); y++ {
				for x := int(r.X); x < int(r.X+r.W); x++ {
					if px := img.RGBAAt(x, y); int(px.B)-int(px.R) > 60 {
						left, right = min(left, x), max(right, x)
					}
				}
			}
			lines[i] = max(right-left, 0)
		}
		return lines, r, img
	}
	similar := func(l [2]int) bool { return min(l[0], l[1])*10 >= max(l[0], l[1])*8 }

	for _, style := range []prefs.Style{prefs.StyleImmersive, prefs.StyleBox} {
		l, r, img := draw(style, Entry{Tgt: zh})
		if !similar(l) {
			t.Errorf("style %d: lines %v wide, want about the same", style, l)
		}
		if beside := img.RGBAAt(int(r.X+r.W)+80, int(r.Y+r.H/2)); style == 0 && beside.R < 250 {
			t.Errorf("the band reaches past its lines: %v beside them", beside)
		}
	}
	for _, e := range []Entry{{Tgt: zh, Pending: true, TgtKind: TgtDraft}, {Tgt: zh, Grows: true}} {
		if l, _, _ := draw(1, e); similar(l) || l[0] < l[1] {
			t.Errorf("%+v: lines %v wide, want the first full", e, l)
		}
	}
	p := prefs.Default("zh-Hans")
	p.Style = prefs.StyleImmersive
	cur := Entry{Key: LineKey(1), Src: "Take this sword.", Tgt: zh, Grows: true}
	tt := ui.NewTester(func(c *ui.Context) { Draw(c, []Entry{cur}, p, 1, width, NoBlock) }, int(width)+24, 400)
	tt.Advance(time.Second)
	tt.Frame()
	cur.Grows = false
	tt.Advance(time.Second)
	tt.Frame()
	r, ok := tt.Find(zh)
	if !ok {
		t.Fatalf("texts %q", tt.Texts())
	}
	img := tt.Image()
	var settled [2]int
	for i := range settled {
		left, right := int(r.X+r.W), 0
		for y := int(r.Y + r.H*float32(i)/2); y < int(r.Y+r.H*float32(i+1)/2); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if px := img.RGBAAt(x, y); int(px.B)-int(px.R) > 60 {
					left, right = min(left, x), max(right, x)
				}
			}
		}
		settled[i] = max(right-left, 0)
	}
	if similar(settled) || settled[0] < settled[1] {
		t.Errorf("streamed line should not re-balance after finishing: %v", settled)
	}
}

func TestSpeakerOnLine(t *testing.T) {
	st := live.State{Lines: []live.Line{{ID: 3, Speaker: 2, Src: "that is mine", Tgt: "那是我的", Outcome: live.Translated}}}
	got := Visible(st, 0, prefs.Prefs{Shown: 2, Display: prefs.DisplayBoth})
	if len(got) != 1 || got[0].Speaker != 2 || got[0].Src != "that is mine" {
		t.Fatalf("%+v", got)
	}
	if got[0].Many {
		t.Error("one voice alone is named")
	}
}

func TestSpeakerNeedsTwoVoices(t *testing.T) {
	p := prefs.Default("zh-Hans")
	p.Speakers, p.Shown, p.Display = true, 3, prefs.DisplayBoth
	st := live.State{Pending: "コメントも", ManyVoices: true, Lines: []live.Line{
		{ID: 1, Speaker: 1, Src: "a", Tgt: "A", Outcome: live.Translated},
		{ID: 2, Speaker: 2, Src: "b", Tgt: "B", Outcome: live.Translated},
	}}
	got := Visible(st, 0, p)
	if len(got) != 3 || !got[0].Many || !got[1].Many || got[0].Speaker != 1 || got[1].Speaker != 2 || !got[2].Pending {
		t.Fatalf("%+v", got)
	}
	st = live.State{ManyVoices: true}
	for id := 1; id <= live.MaxLines; id++ {
		st.Lines = append(st.Lines, live.Line{ID: id, Speaker: 2, Src: "b", Tgt: "B", Outcome: live.Translated})
	}
	if got := Visible(st, 0, p); !got[len(got)-1].Many {
		t.Error("a long turn hides the numbers once the other voice scrolls away")
	}
}

func TestSpeakerWaitingForTranslation(t *testing.T) {
	p := prefs.Default("zh-Hans")
	p.Speakers, p.Shown, p.Display = true, 1, prefs.DisplayBoth
	st := live.State{ManyVoices: true, Lines: []live.Line{
		{ID: 1, Speaker: 1, Src: "a", Tgt: "A", Outcome: live.Translated},
		{ID: 2, Speaker: 2, Src: "b"},
	}}
	got := Visible(st, 0, p)
	if len(got) != 1 || got[0].Src != "b" || got[0].Speaker != 2 || !got[0].Earlier {
		t.Fatalf("%+v", got)
	}
}

func TestSpeakerChip(t *testing.T) {
	p := prefs.Default("zh-Hans")
	p.Speakers, p.Shown = true, 2
	entries := []Entry{
		{Key: LineKey(1), Speaker: 1, Many: true, Src: "that is mine", Lang: "en"},
		{Key: LineKey(2), Many: true, Src: "still listening", Lang: "en", Pending: true},
	}
	tt := ui.NewTester(func(c *ui.Context) { Draw(c, entries, p, 1, 400, NoBlock) }, 460, 200)
	tt.SetDark(false)
	tt.Frame()
	img := tt.Image()
	at, ok := tt.Find("\uFFFC1 that is mine")
	if !ok {
		t.Fatalf("texts %q", tt.Texts())
	}
	warm, dark := 0, 0
	for y := int(at.Y); y < int(at.Y+at.H); y++ {
		for x := int(at.X); x < int(at.X)+24; x++ {
			px := img.RGBAAt(x, y)
			if px.R-px.B > 40 {
				warm++
			}
			if px.R < 200 && px.G < 200 && px.B < 200 {
				dark++
			}
		}
	}
	if warm < 3 || dark < 60 {
		t.Errorf("the capsule: %d warm pixels, %d dark", warm, dark)
	}
	pending, ok := tt.Find("still listening")
	if !ok {
		t.Fatalf("texts %q", tt.Texts())
	}
	if pending.X > 5 {
		t.Errorf("the grey line starts at %v, as if a capsule were before it", pending.X)
	}
}

func TestSpeakerChipIsOneBox(t *testing.T) {
	p := prefs.Default("zh-Hans")
	p.Speakers, p.Shown = true, 2
	p.SetStyle(prefs.StyleImmersive)
	entries := []Entry{{Key: LineKey(1), Speaker: 1, Many: true, Src: "that is mine", Lang: "en"}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Background(ui.Hex("#ffffff")).Fill().Children(func() { Draw(c, entries, p, 1, 400, NoBlock) })
	}, 460, 200)
	tt.SetScale(2)
	tt.Frame()
	img := tt.Image()
	at, ok := tt.Find("￼1 that is mine")
	if !ok {
		t.Fatalf("texts %q", tt.Texts())
	}
	dark := func(x, y int) bool { px := img.RGBAAt(x, y); return px.R < 160 && px.G < 160 && px.B < 160 }
	x0, y0, y1 := int(at.X*2), int(at.Y*2), int((at.Y+at.H)*2)
	for y := y0; y < y1; y++ {
		first, last := -1, -1
		for x := x0; x < x0+120; x++ {
			if dark(x, y) {
				if first < 0 {
					first = x
				}
				last = x
			}
		}
		if first < 0 || last-first < 30 {
			continue
		}
		for x := first; x <= last; x++ {
			if !dark(x, y) {
				t.Fatalf("the capsule breaks at %d,%d: two boxes, not one", x, y)
			}
		}
		return
	}
	t.Fatal("no capsule drawn")
}

func TestSpeakerChipFadesIn(t *testing.T) {
	p := prefs.Default("zh-Hans")
	p.Speakers, p.Shown = true, 2
	entry := Entry{Key: LineKey(1), Speaker: 1, Many: true, Src: "that is mine", Lang: "en", Pending: true}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Background(ui.Hex("#ffffff")).Fill().Children(func() { Draw(c, []Entry{entry}, p, 1, 400, NoBlock) })
	}, 460, 200)
	tt.Frame()
	entry.Pending = false
	tt.Frame()
	dark := func() int {
		at, ok := tt.Find("￼1 that is mine")
		if !ok {
			t.Fatalf("texts %q", tt.Texts())
		}
		img, n := tt.Image(), 0
		for y := int(at.Y); y < int(at.Y+at.H); y++ {
			for x := int(at.X); x < int(at.X)+20; x++ {
				if px := img.RGBAAt(x, y); px.R < 200 && px.G < 200 && px.B < 200 {
					n++
				}
			}
		}
		return n
	}
	committed := dark()
	tt.Advance(300 * time.Millisecond)
	if shown := dark(); committed*2 > shown {
		t.Errorf("the capsule did not fade in: %d dark pixels as the line commits, %d after", committed, shown)
	}
}

func TestStreamingTakesOverDraft(t *testing.T) {
	p := prefs.Default("zh-Hans")
	p.Shown = 2
	st := live.State{Lines: []live.Line{
		{ID: 1, Src: "a", Tgt: "短", Draft: "较长的草稿"},
		{ID: 2, Src: "b", Tgt: "已经追上并超过草稿", Draft: "较长的草稿"},
	}}
	got := Visible(st, 0, p)
	if len(got) != 2 {
		t.Fatalf("%+v", got)
	}
	if got[0].Tgt != "较长的草稿" || got[0].TgtKind != TgtDraft || got[0].Grows {
		t.Errorf("shorter stream should keep draft: %+v", got[0])
	}
	if got[1].Tgt != "已经追上并超过草稿" || got[1].TgtKind != TgtTranslation || !got[1].Grows {
		t.Errorf("longer stream should take over: %+v", got[1])
	}
}

func TestPendingPreviewRender(t *testing.T) {
	p := prefs.Default("zh-Hans")
	p.Display, p.Style, p.Edge = prefs.DisplaySrc, prefs.StyleBox, prefs.EdgeNone
	st := live.State{Pending: "今日は", PendingPreview: "新しいゲーム", PendingLang: "ja"}
	got := Visible(st, 0, p)
	if len(got) != 1 || got[0].Src != "今日は" || got[0].Preview != "新しいゲーム" {
		t.Fatalf("%+v", got)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		Draw(c, got, p, 1, 600, NoBlock)
	}, 640, 300)
	if !tt.HasText("今日は新しいゲーム") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestTextStreamRevealWave(t *testing.T) {
	var s textStream
	t0 := time.Unix(100, 0)
	s.sync("今天", 2, false, false, false, false, t0, true)
	runs, anim, varied, blurred := s.runs(t0)
	if anim || varied || blurred || len(runs) != 1 || runs[0].text != "今天" || runs[0].alpha != 1 {
		t.Fatalf("initial text should settle at once: runs=%+v anim=%v varied=%v blurred=%v", runs, anim, varied, blurred)
	}

	var soft textStream
	soft.sync("今天", 2, true, false, true, true, t0, true)
	softRuns, softAnim, _, softBlur := soft.runs(t0)
	if !softAnim || !softBlur || len(softRuns) < 2 || softRuns[0].alpha <= 0 || softRuns[0].alpha >= 1 {
		t.Fatalf("live start should reveal opening characters softly: runs=%+v anim=%v blur=%v", softRuns, softAnim, softBlur)
	}

	t1 := t0.Add(20 * time.Millisecond)
	s.sync("今天天气，真不错！", 9, false, false, false, false, t1, true)
	runs, anim, varied, blurred = s.runs(t1)
	if !anim || !varied || !blurred || runs[0].text != "今天" || runs[0].alpha != 1 || runs[0].blurAlpha != 0 {
		t.Fatalf("prefix should stay solid while first new rune blurs in: runs=%+v anim=%v blurred=%v", runs, anim, blurred)
	}
	if len(runs) < 3 || runs[1].text != "天" || runs[1].alpha <= 0 || runs[1].blurAlpha <= 0 || runs[len(runs)-1].alpha != 0 {
		t.Fatalf("first unit should emerge with blur while backlog waits: %+v", runs)
	}

	now := t1
	for range 6 {
		now = now.Add(16 * time.Millisecond)
		s.sync("今天天气，真不错！", 9, false, false, false, false, now, true)
	}
	midRuns, midAnim, _, _ := s.runs(now)
	if !midAnim || midRuns[0].alpha != 1 || midRuns[len(midRuns)-1].alpha <= 0 {
		t.Fatalf("pacer should smoothly release all units within ~100ms: %+v", midRuns)
	}

	var single textStream
	single.sync("今", 1, false, false, false, false, t0, true)
	single.sync("今天！", 3, false, false, false, false, t1, true)
	pRuns, _, _, pBlur := single.runs(t1)
	if !pBlur || len(pRuns) != 2 || pRuns[1].text != "天！" || pRuns[1].blurAlpha <= 0 {
		t.Fatalf("closing punctuation should stay attached to preceding character: %+v", pRuns)
	}
	sharpAt := t1.Add(time.Duration(float64(revealFade) * .60))
	sharpRuns, sharpAnim, _, sharpBlur := single.runs(sharpAt)
	if !sharpAnim || sharpBlur || len(sharpRuns) != 2 || sharpRuns[1].alpha <= 0 || sharpRuns[1].alpha >= 1 {
		t.Fatalf("blur should clear before opacity finishes fading: runs=%+v anim=%v blur=%v", sharpRuns, sharpAnim, sharpBlur)
	}

	t3 := now.Add(revealFade + 20*time.Millisecond)
	endRuns, endAnim, endVaried, endBlur := s.runs(t3)
	if endAnim || endVaried || endBlur || len(endRuns) != 1 || endRuns[0].text != "今天天气，真不错！" || endRuns[0].alpha != 1 {
		t.Fatalf("stream should settle cleanly: runs=%+v anim=%v varied=%v blur=%v", endRuns, endAnim, endVaried, endBlur)
	}

	t4 := t3.Add(20 * time.Millisecond)
	s.sync("今天天气，非常好！", 9, false, false, false, false, t4, true)
	rwRuns, rwAnim, _, rwBlur := s.runs(t4)
	if rwAnim || rwBlur || len(rwRuns) != 1 || rwRuns[0].text != "今天天气，非常好！" || rwRuns[0].alpha != 1 {
		t.Fatalf("rewrite of settled text should update in place without dimming or blurring: runs=%+v anim=%v blur=%v", rwRuns, rwAnim, rwBlur)
	}

	t5 := t4.Add(130 * time.Millisecond)
	s.runs(t5)
	s.sync("…天气，非常好！啊", 9, true, false, false, false, t5, true)
	scRuns, scAnim, _, _ := s.runs(t5)
	if !scAnim || scRuns[0].text != "…天气，非常好！" || scRuns[0].alpha != 1 {
		t.Fatalf("left scroll should preserve settled runes: %+v", scRuns)
	}

	var rep textStream
	rep.sync("…ははははは", 6, true, false, false, false, t0, true)
	rep.sync("…はははははは", 7, true, false, false, false, t1, true)
	repRuns, repAnim, _, _ := rep.runs(t1)
	if !repAnim || repRuns[0].text != "…ははははは" || repRuns[0].alpha != 1 {
		t.Fatalf("appending to repeating ellipsized text must not re-fade prefix: %+v", repRuns)
	}

	var dot textStream
	dot.sync("H", 1, false, false, false, false, t0, true)
	dot.sync("Hi.", 3, false, false, false, false, t1, true)
	dotRuns, _, _, _ := dot.runs(t1)
	if len(dotRuns) != 2 || dotRuns[1].text != "i." {
		t.Fatalf("ASCII period should attach to preceding letter: %+v", dotRuns)
	}

	var p textStream
	p.sync("今日は元気", 3, true, false, false, false, t0, true)
	pr0, pAnim0, _, pBlur0 := p.runs(t0)
	if pAnim0 || pBlur0 || len(pr0) != 2 || pr0[0].alpha != 1 || pr0[1].alpha != previewRatio {
		t.Fatalf("initial preview split: runs=%+v anim=%v blur=%v", pr0, pAnim0, pBlur0)
	}
	p.sync("今日は元気", 5, true, false, false, false, t1, true)
	prMid, pAnimMid, _, pBlurMid := p.runs(t1.Add(promoFade / 2))
	if !pAnimMid || pBlurMid || len(prMid) != 2 || prMid[1].alpha <= previewRatio || prMid[1].alpha >= 1 {
		t.Fatalf("promoted runes should brighten smoothly without blur: runs=%+v anim=%v blur=%v", prMid, pAnimMid, pBlurMid)
	}
	prDone, pAnimDone, _, _ := p.runs(t1.Add(promoFade + time.Millisecond))
	if pAnimDone || len(prDone) != 1 || prDone[0].alpha != 1 {
		t.Fatalf("promoted runes should finish at full alpha: runs=%+v anim=%v", prDone, pAnimDone)
	}

	var e textStream
	e.sync("上一句的翻译", 6, false, true, false, false, t0, true)
	e.sync("上一句新译文", 6, false, false, false, false, t1, true)
	erRuns, erAnim, _, erBlur := e.runs(t1)
	if !erAnim || !erBlur || erRuns[0].alpha >= 1 {
		t.Fatalf("leaving earlier mode should wave in fresh translation: %+v", erRuns)
	}
}

func TestOlderOpacityFullAndStreamingPixelFade(t *testing.T) {
	p := prefs.Default("en")
	p.Display, p.Style, p.Edge, p.SrcColor, p.Shown = prefs.DisplaySrc, prefs.StyleBox, prefs.EdgeNone, "#ff0000", 3
	p.TextOpacity, p.BoxOpacity = 100, 100
	entries := []Entry{
		{Key: LineKey(1), Src: "AAAA"},
		{Key: LineKey(2), Src: "BBBB"},
		{Key: LineKey(3), Src: "CCCC"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		Draw(c, entries, p, 1, 600, NoBlock)
	}, 640, 300)
	maxRed := func(text string) uint8 {
		r, ok := tt.Find(text)
		if !ok {
			t.Fatalf("missing %q in %q", text, tt.Texts())
		}
		img := tt.Image()
		var peak uint8
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if px := img.RGBAAt(x, y); px.R > peak {
					peak = px.R
				}
			}
		}
		return peak
	}
	if a, c := maxRed("AAAA"), maxRed("CCCC"); a < 245 || c < 245 {
		t.Errorf("default OlderOpacity=100 should keep older lines full brightness: oldest=%d newest=%d", a, c)
	}

	stream := Entry{Key: LineKey(9), Src: "HEAD", Grows: true}
	st := ui.NewTester(func(c *ui.Context) {
		Draw(c, []Entry{stream}, p, 1, 600, NoBlock)
	}, 640, 200)
	st.Frame()
	stream.Src = "HEAD       TAIL"
	st.Frame()
	tailRed := func() uint8 {
		r, ok := st.Find("HEAD       TAIL")
		if !ok {
			t.Fatalf("texts %q", st.Texts())
		}
		img := st.Image()
		var peak uint8
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X + r.W*0.75); x < int(r.X+r.W); x++ {
				if px := img.RGBAAt(x, y); px.R > peak {
					peak = px.R
				}
			}
		}
		return peak
	}
	atStart := tailRed()
	st.Advance(320 * time.Millisecond)
	atEnd := tailRed()
	if atStart >= 80 || atEnd < 240 {
		t.Errorf("streamed tail should fade in smoothly: start=%d end=%d", atStart, atEnd)
	}
}

func TestReserveTgtSlotKeepsOlderLineSteady(t *testing.T) {
	for _, tc := range []struct {
		name     string
		style    prefs.Style
		tgtFirst bool
	}{
		{"immersive", prefs.StyleImmersive, false},
		{"box", prefs.StyleBox, false},
		{"box-tgt-first", prefs.StyleBox, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := prefs.Default("zh-Hans")
			p.Display, p.Style, p.TgtFirst, p.Align, p.Shown = prefs.DisplayBoth, tc.style, tc.tgtFirst, prefs.AlignCenter, 2
			entries := []Entry{
				{Key: LineKey(1), Src: "前のセリフ", Lang: "ja", Tgt: "上一句台词"},
				{Key: LineKey(2), Src: "次のセリフ", Lang: "ja", Pending: true},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Justify(ui.End).Gap(8).Children(func() {
					Draw(c, entries, p, 1, 600, NoBlock)
				})
			}, 640, 300)
			tt.Advance(time.Second)
			tt.Frame()
			r1, ok := tt.Find("上一句台词")
			if !ok {
				t.Fatalf("missing older line: %q", tt.Texts())
			}

			entries[1] = Entry{Key: LineKey(2), Src: "次のセリフ。", Lang: "ja", Grows: true}
			tt.Advance(time.Second)
			tt.Frame()
			r2, ok := tt.Find("上一句台词")
			if !ok {
				t.Fatalf("missing older line while translating: %q", tt.Texts())
			}

			entries[1] = Entry{Key: LineKey(2), Src: "次のセリフ。", Lang: "ja", Tgt: "下一句台词。", Grows: true}
			tt.Advance(time.Second)
			tt.Frame()
			r3, ok := tt.Find("上一句台词")
			if !ok {
				t.Fatalf("missing older line after tgt arrives: %q", tt.Texts())
			}
			if diff := r1.Y - r2.Y; diff < -0.5 || diff > 0.5 {
				t.Errorf("older line shifted on commit without draft: pendingY=%.1f translatingY=%.1f", r1.Y, r2.Y)
			}
			if diff := r1.Y - r3.Y; diff < -0.5 || diff > 0.5 {
				t.Errorf("older line shifted when tgt arrived: pendingY=%.1f tgtY=%.1f", r1.Y, r3.Y)
			}
		})
	}
}

func TestEarlierCarryOverSettlesAndTargetPreviewStyles(t *testing.T) {
	t0 := time.Unix(100, 0)
	var carried textStream
	carried.sync("上一句的译文", 6, false, true, true, false, t0, true)
	runs, anim, varied, blurred := carried.runs(t0)
	if anim || varied || blurred || len(runs) != 1 || runs[0].alpha != 1 {
		t.Fatalf("carried-over earlier translation should settle immediately: runs=%+v anim=%v varied=%v blurred=%v", runs, anim, varied, blurred)
	}
	carried.sync("这一句新译文", 6, false, false, true, false, t0.Add(20*time.Millisecond), true)
	nextRuns, nextAnim, _, nextBlur := carried.runs(t0.Add(20 * time.Millisecond))
	if !nextAnim || !nextBlur || nextRuns[0].alpha >= 1 {
		t.Fatalf("leaving earlier mode should still wave in fresh translation: runs=%+v anim=%v blur=%v", nextRuns, nextAnim, nextBlur)
	}

	p := prefs.Default("zh-Hans")
	p.Src, p.Shown, p.Display = "auto", 2, prefs.DisplayBoth
	st := live.State{Pending: "我们", PendingPreview: "出发吧", PendingLang: "zh"}
	got := Visible(st, 0, p)
	if len(got) != 1 || got[0].Src != "" || got[0].Tgt != "我们" || got[0].TgtPreview != "出发吧" || !got[0].Pending {
		t.Fatalf("target-language speech should preserve preview boundary: %+v", got)
	}
	p.Display = prefs.DisplayTgt
	specOnly := Visible(live.State{PendingPreview: "出发吧", PendingLang: "zh"}, 0, p)
	if len(specOnly) != 1 || specOnly[0].Tgt != "" || specOnly[0].TgtPreview != "出发吧" {
		t.Fatalf("speculative-only target-language speech should stay visible: %+v", specOnly)
	}
	p.Edge, p.Style, p.TgtColor, p.TextOpacity, p.BoxOpacity = prefs.EdgeNone, prefs.StyleBox, "#ff0000", 100, 100
	tt := ui.NewTester(func(c *ui.Context) {
		Draw(c, got, p, 1, 600, NoBlock)
	}, 640, 200)
	tt.Advance(time.Second)
	tt.Frame()
	r, ok := tt.Find("我们出发吧")
	if !ok {
		t.Fatalf("missing target preview text: %q", tt.Texts())
	}
	img := tt.Image()
	peak := func(x0, x1 int) uint8 {
		var hi uint8
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := x0; x < x1; x++ {
				if px := img.RGBAAt(x, y); px.R > hi {
					hi = px.R
				}
			}
		}
		return hi
	}
	confirmedPeak := peak(int(r.X), int(r.X+r.W*0.35))
	previewPeak := peak(int(r.X+r.W*0.65), int(r.X+r.W))
	if confirmedPeak < 180 || previewPeak >= confirmedPeak-25 {
		t.Errorf("target preview should stay softer than confirmed prefix: confirmed=%d preview=%d", confirmedPeak, previewPeak)
	}
}

func TestCommittedLineKeepsTextWhenScrolledBack(t *testing.T) {
	p := prefs.Default("zh-Hans")
	p.Src, p.Display, p.Shown, p.Align = "en", prefs.DisplayBoth, 2, prefs.AlignLeft
	p.Edge, p.Style, p.TgtColor, p.TextOpacity, p.BoxOpacity = prefs.EdgeNone, prefs.StyleBox, "#ff0000", 100, 100
	st := live.State{Lines: []live.Line{
		{ID: 1, Src: "So this is the canvas.", Lang: "en", Tgt: "这就是画布。", Outcome: live.Translated},
		{ID: 2, Src: "Let's take a look at the canvas we have here.", Lang: "en", Draft: "那我们来看看这里的画布吧。"},
		{ID: 3, Src: "Right.", Lang: "en", Draft: "对。"},
	}}
	tt := ui.NewTester(func(c *ui.Context) { Draw(c, Visible(st, 0, p), p, 1, 600, NoBlock) }, 640, 400)
	tt.Advance(2 * time.Second)
	tt.Frame()

	st.Pending = "We"
	tt.Advance(time.Second)
	tt.Frame()
	if tt.HasText("那我们来看看这里的画布吧。") {
		t.Fatalf("the oldest line should scroll out while a new line is heard: %q", tt.Texts())
	}
	st.Pending = ""
	tt.Frame()

	r, ok := tt.Find("那我们来看看这里的画布吧。")
	if !ok {
		t.Fatalf("the line should come back once the heard text is dropped: %q", tt.Texts())
	}
	img := tt.Image()
	var tail uint8
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X + r.W*.6); x < int(r.X+r.W); x++ {
			tail = max(tail, img.RGBAAt(x, y).R)
		}
	}
	if tail < 120 {
		t.Errorf("a line that comes back into view should show its text at once, not stream it in again: tail red=%d", tail)
	}
}

func TestCopyButtons(t *testing.T) {
	p := prefs.Default("zh-Hans")
	tt := ui.NewTester(func(c *ui.Context) {
		Draw(c, []Entry{{Key: LineKey(1), Src: "こんばんは", Tgt: "晚上好"}}, p, 1, 600, NoBlock)
	}, 640, 300)
	tt.Advance(time.Second)
	tt.Frame()
	if _, ok := tt.Find(locales.CopySource()); ok {
		t.Fatal("the copy button shows without hovering the original")
	}
	src, _ := tt.Find("こんばんは")
	tt.Move(src.X+src.W/2, src.Y+src.H/2)
	tt.Frame()
	btn, ok := tt.Find(locales.CopySource())
	if !ok || btn.X < src.X+src.W {
		t.Fatalf("the original's button at %v, text at %v: %q", btn, src, tt.Texts())
	}
	if err := tt.Click(locales.CopySource()); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "こんばんは" {
		t.Errorf("copied %q, want the original", got)
	}
	tt.Move(600, 250)
	tt.Frame()
	if _, ok := tt.Find(locales.CopySource()); ok {
		t.Fatal("the copy button stays after the pointer leaves the original")
	}
	tgt, _ := tt.Find("晚上好")
	tt.Move(tgt.X+tgt.W/2, tgt.Y+tgt.H/2)
	tt.Frame()
	if err := tt.Click(locales.CopyTranslation()); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "晚上好" {
		t.Errorf("copied %q, want the translation", got)
	}
}

func TestRecordCopyButtons(t *testing.T) {
	p := prefs.Default("zh-Hans")
	e := Entry{Key: LineKey(1), Src: "こんばんは", Tgt: "晚上好"}
	tt := ui.NewTester(func(c *ui.Context) { Record(c, e, p, 1, 600, false) }, 640, 300)
	tt.Advance(time.Second)
	tt.Frame()
	if _, ok := tt.Find(locales.CopySource()); ok {
		t.Fatal("the copy button shows without hovering the original")
	}
	src, _ := tt.Find("こんばんは")
	tt.Move(src.X+src.W/2, src.Y+src.H/2)
	tt.Frame()
	if err := tt.Click(locales.CopySource()); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "こんばんは" {
		t.Errorf("copied %q, want the original", got)
	}
	tgt, _ := tt.Find("晚上好")
	tt.Move(tgt.X+tgt.W/2, tgt.Y+tgt.H/2)
	tt.Frame()
	if err := tt.Click(locales.CopyTranslation()); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "晚上好" {
		t.Errorf("copied %q, want the translation", got)
	}
}
