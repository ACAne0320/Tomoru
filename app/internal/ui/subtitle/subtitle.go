package subtitle

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"tomoru/internal/lang"
	"tomoru/internal/live"
	"tomoru/internal/prefs"
	"tomoru/internal/samples"
	"tomoru/internal/translate"
	"tomoru/internal/ui/kit"
	"tomoru/locales"
)

var (
	presets = map[prefs.Font]string{
		prefs.FontSerif:   "Songti SC, Hiragino Mincho ProN, AppleMyungjo, SimSun, Yu Mincho, Batang, Noto Serif CJK SC",
		prefs.FontRounded: "Yuanti SC, Hiragino Maru Gothic ProN",
	}
	TextColors = []string{"#ffffff", "#c8c8c8", "#ffec8c", "#f5a524", "#ffb3cf", "#7fdbff", "#a8f0a0"}
	EdgeColors = []string{"#000000", "#1e2259", "#4a3200", "#4a1030", "#ffffff"}
)

type Scheme struct{ ID, Src, Tgt, Edge string }

var SpeakerColors = []string{"#ff8f6b", "#b49bff", "#7ed98b", "#ffd166", "#5ccfe6", "#ff86b8", "#9fb4ff", "#d9c49a"}

func SpeakerColor(n int) ui.Color { return ui.Hex(SpeakerColors[(n-1)%len(SpeakerColors)]) }

var Schemes = []Scheme{
	{"ice", "#ffffff", "#7fdbff", "#1e2259"},
	{"amber", "#ffffff", "#f5a524", "#1e2259"},
	{"classic", "#ffffff", "#ffec8c", "#000000"},
	{"sakura", "#ffffff", "#ffb3cf", "#4a1030"},
	{"mint", "#ffffff", "#a8f0a0", "#000000"},
	{"focus", "#c8c8c8", "#ffffff", "#000000"},
}

type Entry struct {
	Key        EntryKey
	Speaker    int
	Many       bool
	Src, Tgt   string
	Preview    string
	TgtPreview string
	Lang       string
	Pending    bool
	TgtKind    TgtKind
	Earlier    bool
	Swaps      bool
	Grows      bool
}

type EntryKey struct {
	rolled bool
	n      int64
}

func LineKey(id int) EntryKey { return EntryKey{n: int64(id)} }

func RunLineKey(run, id int) EntryKey { return EntryKey{n: int64(run)<<32 | int64(id)} }

func rollKey(n int64) EntryKey { return EntryKey{rolled: true, n: n} }

type TgtKind int

const (
	TgtTranslation TgtKind = iota
	TgtDraft
	TgtNote
)

func (e Entry) DimTgt() bool { return e.Earlier || e.TgtKind == TgtNote }

const appLang = ""

func Visible(st live.State, since int, p prefs.Prefs) []Entry {
	n := int(p.Shown)
	many := st.ManyVoices
	var all []Entry
	for _, l := range st.Lines {
		if l.ID < since {
			continue
		}
		if e, ok := FromLine(l, many, p); ok {
			e.Key = LineKey(l.ID)
			all = append(all, e)
		}
	}
	next := 1
	if k := len(st.Lines); k > 0 {
		next = st.Lines[k-1].ID + 1
	}
	if e, ok := Heard(st, p); ok {
		e.Key = LineKey(next)
		all = append(all, e)
	}
	if k := len(all); p.Display == prefs.DisplayBoth && n == 1 && k >= 2 && all[k-1].Tgt == "" && all[k-1].TgtPreview == "" && all[k-2].Tgt != "" {
		cur, prev := all[k-1], all[k-2]
		return []Entry{{Key: cur.Key, Speaker: cur.Speaker, Src: cur.Src, Preview: cur.Preview, Lang: cur.Lang, Pending: cur.Pending, Many: cur.Many, Tgt: prev.Tgt, TgtKind: prev.TgtKind, Earlier: true, Swaps: true, Grows: prev.Grows}}
	}
	return all[max(0, len(all)-n):]
}

func FromLine(l live.Line, many bool, p prefs.Prefs) (Entry, bool) {
	e := Entry{Speaker: l.Speaker, Many: many, Src: l.Src, Tgt: l.Tgt, Lang: spoken(l.Lang, p), Swaps: l.Draft != ""}
	switch {
	case p.Display == prefs.DisplaySrc:
		e.Tgt, e.Swaps = "", false
	case l.AsSaid:
		e.Src, e.Tgt = "", l.Src
	case l.Draft != "" && !l.Done() && utf8.RuneCountInString(l.Tgt) < utf8.RuneCountInString(l.Draft):
		e.Tgt, e.TgtKind = l.Draft, TgtDraft
	case l.Err != nil:
		e.Tgt, e.TgtKind = Failure(l.Err), TgtNote
	default:
		e.Grows = !l.Done()
	}
	return e, p.Display != prefs.DisplayTgt || e.Tgt != ""
}

func Heard(st live.State, p prefs.Prefs) (Entry, bool) {
	if st.Pending == "" && st.PendingPreview == "" {
		return Entry{}, false
	}
	draft := st.Draft
	if p.Display == prefs.DisplaySrc {
		draft = ""
	}
	e := Entry{Many: st.ManyVoices, Src: st.Pending, Preview: st.PendingPreview, Lang: spoken(st.PendingLang, p), Pending: true, Tgt: draft, Swaps: draft != ""}
	if draft != "" {
		e.TgtKind = TgtDraft
	}
	if st.PendingLang == p.Tgt && p.Display != prefs.DisplaySrc {
		e.Src, e.Preview, e.Tgt, e.TgtPreview = "", "", st.Pending, st.PendingPreview
	}
	return e, p.Display != prefs.DisplayTgt || e.Tgt != "" || e.TgtPreview != ""
}

func spoken(heard string, p prefs.Prefs) string {
	if heard == "" && p.Src != lang.Auto {
		return p.Src
	}
	return heard
}

func Failure(err error) string {
	var status *translate.StatusError
	var netErr net.Error
	var opErr *net.OpError
	switch {
	case errors.Is(err, live.ErrBehind):
		return locales.TranslationSkipped()
	case errors.As(err, &status) && (status.Status == http.StatusUnauthorized || status.Status == http.StatusForbidden):
		return locales.TranslationKeyRefused()
	case errors.As(err, &status) && (status.Status == http.StatusPaymentRequired || status.Status == http.StatusTooManyRequests):
		return locales.TranslationLimited()
	case errors.As(err, &status):
		return locales.TranslationHTTPStatus(status.Status)
	case errors.Is(err, translate.ErrStalled):
		return locales.TranslationStalled()
	case errors.Is(err, translate.ErrEmpty):
		return locales.TranslationEmpty()
	case errors.Is(err, translate.ErrOnlyThinking):
		return locales.TranslationOnlyThinking()
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &netErr) && netErr.Timeout():
		return locales.TranslationTimedOut()
	case errors.As(err, &opErr):
		return locales.TranslationUnreachable()
	}
	return locales.TranslationFailed()
}

func Samples(p prefs.Prefs) []Entry {
	var out []Entry
	from := len(samples.Lines) - min(int(p.Shown), len(samples.Lines))
	for i, s := range samples.Lines[from:] {
		out = append(out, Entry{Key: EntryKey{n: int64(-1 - from - i)}, Src: samples.In(s, sampleSrc(p)), Lang: sampleSrc(p), Tgt: samples.In(s, p.Tgt)})
	}
	return out
}

func sampleSrc(p prefs.Prefs) string {
	switch {
	case p.Src != lang.Auto:
		return p.Src
	case p.Tgt == "en":
		return "ja"
	}
	return "en"
}

const RollEvery = 2400 * time.Millisecond

func Sample(p prefs.Prefs, n int64) Entry {
	l := int64(len(samples.Lines))
	s := samples.Lines[(n%l+l)%l]
	return Entry{Key: rollKey(n), Src: samples.In(s, sampleSrc(p)), Lang: sampleSrc(p), Tgt: samples.In(s, p.Tgt)}
}

func MixedSample(p prefs.Prefs) Entry { return Sample(p, samples.MixedScript) }

func Rolling(p prefs.Prefs, now time.Time) ([]Entry, time.Duration) {
	every := RollEvery.Milliseconds()
	n := now.UnixMilli() / every
	var out []Entry
	for j := n - int64(min(int(p.Shown), len(samples.Lines))) + 1; j <= n; j++ {
		out = append(out, Sample(p, j))
	}
	return out, time.Duration(every-now.UnixMilli()%every) * time.Millisecond
}

const lineHeight = 1.35

const bandPadY, bandPadX = 6, 14

func SlotHeight(p prefs.Prefs, k float32, boxed bool) float32 {
	h := float32(p.SrcSize*2+p.TgtSize*2)*lineHeight*k + 2*k
	switch p.Display {
	case prefs.DisplayTgt:
		h = float32(p.TgtSize*2) * lineHeight * k
	case prefs.DisplaySrc:
		h = float32(p.SrcSize*2) * lineHeight * k
	}
	if boxed && p.Style == prefs.StyleBox {
		h += 2 * bandPadY * k
	}
	return h
}

func NewestHeight(c *ui.Context, p prefs.Prefs, k float32) float32 {
	lines := func(code string, size float64, n int) float32 {
		_, h := c.MeasureText(0, ui.Span{Text: "Ag" + measureSample(code), Font: family(p), Size: float32(size) * k, Weight: 700, Lang: code})
		return float32(n) * h
	}
	h := lines(sampleSrc(p), p.SrcSize, 2) + 2*k + lines(p.Tgt, p.TgtSize, 3)
	switch p.Display {
	case prefs.DisplayTgt:
		h = lines(p.Tgt, p.TgtSize, 3)
	case prefs.DisplaySrc:
		h = lines(sampleSrc(p), p.SrcSize, 3)
	}
	if p.Style == prefs.StyleBox {
		h += 2 * bandPadY * k
	}
	return h
}

func Align(p prefs.Prefs) ui.Align {
	if p.Align == prefs.AlignCenter {
		return ui.Center
	}
	return ui.Start
}

var Follows = ui.ElementTransition{Colors: true, Duration: 160 * time.Millisecond}

type srcStreamKey struct{}
type tgtStreamKey struct{}

const NoBlock = 1e9

func Draw(c *ui.Context, entries []Entry, p prefs.Prefs, k, width, bareBelow float32) (top float32) {
	align := Align(p)
	band := p.Style == prefs.StyleBox
	opacity := float32(p.TextOpacity) / 100
	now := c.Now()
	animate := !c.Instant() && !c.Preferences().ReduceMotion
	animating := false
	for i, e := range entries {
		srcLang := e.Lang
		age := len(entries) - 1 - i
		roll := ui.ElementTransition{
			Position:  true,
			Animation: &ui.Animation{Spring: ui.SpringOptions{Duration: 450 * time.Millisecond}, Delay: time.Duration(age) * 34 * time.Millisecond},
			Enter:     &ui.Motion{Y: 16 * k},
			Exit:      &ui.Motion{Y: -16 * k},
		}
		sentence := ui.Column(c.Key(e.Key)).AlignSelf(ui.Stretch).Transition(roll)
		fade := float32(1)
		if age > 0 {
			base := float32(p.OlderOpacity) / 100
			fade = base * (1 - (1-base)*min(.54, .32*float32(age-1)))
		}
		sentence.Opacity(sentence.Animate("fade", fade, 340*time.Millisecond))
		b := sentence.Bounds()
		if b.H > 0 && (top == 0 || b.Y < top) {
			top = b.Y
		}
		boxed := b.H > 0 && b.Y < bareBelow || bareBelow == NoBlock
		chip := 0
		if p.Speakers && e.Speaker > 0 && e.Many && !e.Pending {
			chip = e.Speaker
		}
		chipIn := sentence.Animate("chip", float32(min(chip, 1)), 240*time.Millisecond)
		showsSrc := (e.Src != "" || e.Preview != "") && p.Display != prefs.DisplayTgt
		showsTgt := (e.Tgt != "" || e.TgtPreview != "") && p.Display != prefs.DisplaySrc
		srcTargetDim := float32(1)
		if e.Pending {
			srcTargetDim = .8
		}
		srcDim := sentence.Animate("srcDim", srcTargetDim, 260*time.Millisecond)
		tgtTargetDim := float32(1)
		switch {
		case e.DimTgt():
			tgtTargetDim = .5
		case e.TgtKind == TgtDraft || (e.Pending && !showsTgt):
			tgtTargetDim = .72
		case e.Pending && !showsSrc:
			tgtTargetDim = .8
		}
		tgtDim := sentence.Animate("tgtDim", tgtTargetDim, 260*time.Millisecond)
		srcStream := ui.Local(sentence, srcStreamKey{}, func() textStream { return textStream{} })
		tgtStream := ui.Local(sentence, tgtStreamKey{}, func() textStream { return textStream{} })
		srcText := ""
		stableCount := 0
		if showsSrc {
			if e.Pending && e.Preview != "" {
				stable, spec := fitPending(c, p, e.Src, e.Preview, srcLang, float32(p.SrcSize)*k, width-36*k)
				srcText = stable + spec
				stableCount = utf8.RuneCountInString(stable)
			} else if e.Pending {
				srcText = fitTail(c, p, e.Src, srcLang, float32(p.SrcSize)*k, width-36*k)
				stableCount = utf8.RuneCountInString(srcText)
			} else {
				srcText = e.Src
				stableCount = utf8.RuneCountInString(srcText)
			}
		}
		srcStream.sync(srcText, stableCount, e.Pending, false, e.Pending, e.Pending, now, animate)
		srcRuns, srcAnim, srcVaried, srcBlurred := srcStream.runs(now)
		tgtText := ""
		tgtStable := 0
		tgtPending := false
		if showsTgt {
			tgtText = e.Tgt + e.TgtPreview
			tgtStable = utf8.RuneCountInString(e.Tgt)
			tgtPending = e.Pending && e.TgtPreview != ""
		}
		tgtLive := (e.Pending && !e.Earlier) || e.Grows || e.TgtKind == TgtDraft
		tgtStream.sync(tgtText, tgtStable, tgtPending, e.Earlier, tgtLive, e.Pending && !e.Earlier, now, animate)
		tgtRuns, tgtAnim, tgtVaried, tgtBlurred := tgtStream.runs(now)
		animating = animating || srcAnim || tgtAnim
		reserveBelow := p.Display == prefs.DisplayBoth && (e.Pending || e.Grows) && !showsTgt
		sentence.Children(func() {
			if reserveBelow && band && p.TgtFirst {
				reserveLine(c, p, k).Margin(0, 0, 2*k, 0)
			}
			lines := ui.Column(c).AlignSelf(align).AlignItems(align).Gap(2 * k)
			if band {
				bg := ui.RGBA(0, 0, 0, 0)
				if boxed {
					bg = ui.RGBA(0, 0, 0, float32(p.BoxOpacity)/100)
				}
				lines = lines.Background(bg).Radius(8*k).Padding(bandPadY*k, bandPadX*k).Transition(Follows)
			}
			lines.Children(func() {
				srcChip, tgtChip := 0, 0
				switch {
				case chip == 0:
				case showsTgt && !e.Earlier && (p.TgtFirst || !showsSrc):
					tgtChip = chip
				case showsSrc:
					srcChip = chip
				}
				src := func() {
					if !showsSrc {
						return
					}
					n := 2
					if p.Display == prefs.DisplaySrc && age == 0 {
						n = 3
					}
					if e.Pending {
						n = 1
					}
					bal := !e.Pending && !srcStream.streamed
					if e.Src == "" {
						line(c, p, srcText, srcLang, float32(p.SrcSize)*k, ui.Hex(p.SrcColor), n, bal, width-28*k, srcChip, chipIn, srcRuns, srcVaried, srcBlurred, e.Pending).Opacity(srcDim * opacity)
					} else {
						copyable(c, e.Src, true, ui.Hex(p.SrcColor), float32(p.SrcSize)*k, func() ui.Element {
							return line(c, p, srcText, srcLang, float32(p.SrcSize)*k, ui.Hex(p.SrcColor), n, bal, width-28*k, srcChip, chipIn, srcRuns, srcVaried, srcBlurred, e.Pending).Opacity(srcDim * opacity)
						})
					}
				}
				tgt := func() {
					if !showsTgt {
						if reserveBelow && !band {
							reserveLine(c, p, k)
						}
						return
					}
					n := 2
					if age == 0 {
						n = 3
					}
					tgtLang := p.Tgt
					if e.TgtKind == TgtNote {
						tgtLang = appLang
					}
					bal := !e.Pending && !e.Grows && !tgtStream.streamed
					tgtCopy := e.Tgt
					if tgtCopy == "" {
						tgtCopy = e.TgtPreview
					}
					if tgtCopy == "" {
						line(c, p, tgtText, tgtLang, float32(p.TgtSize)*k, ui.Hex(p.TgtColor), n, bal, width-28*k, tgtChip, chipIn, tgtRuns, tgtVaried, tgtBlurred, tgtLive).Opacity(tgtDim * opacity)
					} else {
						copyable(c, tgtCopy, false, ui.Hex(p.TgtColor), float32(p.TgtSize)*k, func() ui.Element {
							return line(c, p, tgtText, tgtLang, float32(p.TgtSize)*k, ui.Hex(p.TgtColor), n, bal, width-28*k, tgtChip, chipIn, tgtRuns, tgtVaried, tgtBlurred, tgtLive).Opacity(tgtDim * opacity)
						})
					}
				}
				if p.TgtFirst {
					tgt()
					src()
				} else {
					src()
					tgt()
				}
			})
			if reserveBelow && band && !p.TgtFirst {
				reserveLine(c, p, k).Margin(2*k, 0, 0, 0)
			}
		})
	}
	if animating {
		c.AnimationFrame()
	}
	return top
}

func reserveLine(c *ui.Context, p prefs.Prefs, k float32) ui.Element {
	t := ui.Text(c, measureSample(p.Tgt)).Lang(p.Tgt).FontSize(float32(p.TgtSize) * k).Bold().MaxLines(1).Opacity(0)
	if f := family(p); f != "" {
		t = t.Font(f)
	}
	return t
}

func measureSample(code string) string {
	switch {
	case lang.Chinese(code):
		return "中"
	case code == "ja":
		return "あ"
	case code == "ko":
		return "한"
	default:
		return "Ag"
	}
}

func family(p prefs.Prefs) string {
	if f, ok := presets[p.Font]; ok {
		return f
	}
	if p.Font == prefs.FontSystem {
		return ""
	}
	return string(p.Font)
}

func fitTail(c *ui.Context, p prefs.Prefs, s, code string, size, width float32) string {
	cjk := lang.CJK(code)
	measure := func(t string) float32 {
		w, _ := c.MeasureText(0, ui.Span{Text: t, Font: family(p), Size: size, Weight: 700, Lang: code})
		return w
	}
	if measure(s) <= width {
		return s
	}
	r := []rune(s)
	lo, hi := 1, len(r)
	for lo < hi {
		mid := (lo + hi) / 2
		if measure("…"+string(r[mid:])) <= width {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	end := string(r[lo:])
	if i := strings.IndexByte(end, ' '); !cjk && i >= 0 && i < 16 {
		end = end[i+1:]
	}
	return "…" + end
}

func fitPending(c *ui.Context, p prefs.Prefs, stable, spec, code string, size, width float32) (string, string) {
	fitted := fitTail(c, p, stable+spec, code, size, width)
	specLen := utf8.RuneCountInString(spec)
	rs := []rune(fitted)
	if len(rs) <= specLen {
		return "", fitted
	}
	cut := len(rs) - specLen
	return string(rs[:cut]), string(rs[cut:])
}

func blurRadiusFor(size float32) float32 { return max(2.2, size*.16) }

func streamSpan(r streamRun, col ui.Color, blurRadius float32, font, lang string, size float32, weight int) ui.Span {
	sp := ui.Span{Text: r.text, Font: font, Size: size, Weight: weight, Lang: lang}
	if r.alpha > 0 {
		sp.Color = col.Alpha(r.alpha)
	}
	if r.blurAlpha > 0 {
		sp.Shadow = ui.NewTextShadow(0, 0, blurRadius, col.Alpha(r.blurAlpha))
	}
	return sp
}

func copyable(c *ui.Context, text string, source bool, col ui.Color, size float32, content func() ui.Element) ui.Element {
	return ui.Row(c).Gap(size * .25).AlignItems(ui.Center).Children(func() {
		content()
		label := locales.CopyTranslation()
		if source {
			label = locales.CopySource()
		}
		side := max(float32(18), size*.85)
		b := ui.ButtonBase(c).Label(label).Tooltip(label).Size(side, side).Shrink(0).Radius(side / 2).
			Justify(ui.Center).AlignItems(ui.Center).TextColor(col.Alpha(.62))
		if b.Hovered() {
			b = b.Background(ui.RGBA(255, 255, 255, .16)).TextColor(col.Alpha(1))
		}
		if b.Clicked() {
			c.Services().WriteClipboard(text)
			c.Toast(locales.Copied())
		}
		b = b.Children(func() { kit.CopyIcon(c, size*.62) })
		ui.Overlay(c, func() {
			hit := ui.ButtonBase(c).Label(label).Tooltip(label).Size(side, side).Shrink(0).Radius(side/2).
				Justify(ui.Center).AlignItems(ui.Center).TextColor(col.Alpha(.62)).AttachTo(b, ui.AnchorTopLeft, ui.AnchorTopLeft)
			if hit.Hovered() {
				hit = hit.Background(ui.RGBA(255, 255, 255, .16)).TextColor(col.Alpha(1))
			}
			if hit.Clicked() {
				c.Services().WriteClipboard(text)
				c.Toast(locales.Copied())
			}
			hit.Children(func() { kit.CopyIcon(c, size*.62) })
		})
	})
}

func line(c *ui.Context, p prefs.Prefs, s, lang string, size float32, col ui.Color, lines int, balance bool, width float32, chip int, chipIn float32, runs []streamRun, varied, blurred, live bool) ui.Element {
	blurRadius := blurRadiusFor(size)
	var t ui.Element
	switch {
	case chip > 0:
		t = chipLine(c, p, s, lang, size, col, lines, chip, chipIn, runs, varied || live, blurRadius)
	case varied || live:
		spans := make([]ui.Span, 0, max(1, len(runs)))
		if len(runs) > 0 {
			for _, r := range runs {
				spans = append(spans, streamSpan(r, col, blurRadius, "", "", 0, 0))
			}
		} else {
			spans = append(spans, ui.Span{Text: s, Color: col})
		}
		t = ui.RichText(c, spans...).Lang(lang).FontSize(size).Bold().TextAlign(Align(p)).TextColor(ui.Color{}).MaxLines(lines)
	default:
		t = ui.Text(c, s).Lang(lang).FontSize(size).Bold().TextAlign(Align(p)).TextColor(col).MaxLines(lines)
	}
	if f := family(p); f != "" {
		t = t.Font(f)
	}
	switch {
	case balance && p.Style == prefs.StyleBox:
		t = t.MaxWidth(balanced(c, ui.Span{Text: s, Font: family(p), Size: size, Weight: 700, Lang: lang}, width, lines))
	case balance:
		t = t.Balance()
	}
	if p.Edge == prefs.EdgeOutline || p.Edge == prefs.EdgeShadow {
		extra := float32(0)
		if blurred || live {
			extra = blurRadius * 1.5
		}
		t = t.Effect(edgeFor(p, size, extra))
	}
	return t
}

const chipPadX, chipGap, chipPadY, chipAnchor = 5, 3, 2, .01

func chipLine(c *ui.Context, p prefs.Prefs, s, lang string, size float32, col ui.Color, lines, chip int, shown float32, runs []streamRun, varied bool, blurRadius float32) ui.Element {
	d := size * .62
	anchor := ui.Span{Text: "\uFFFC", ObjectWidth: chipAnchor, ObjectHeight: d}
	num := ui.Span{Text: strconv.Itoa(chip), Font: family(p), Size: size, Weight: 700, Lang: lang, Color: col.Alpha(shown),
		PaddingX: chipPadX, PaddingStart: d + chipGap, PaddingY: chipPadY, Radius: (size*1.32 + 2*chipPadY) / 2, Background: ui.RGBA(0, 0, 0, .55*shown)}
	var spans []ui.Span
	if varied {
		spans = make([]ui.Span, 0, 3+len(runs))
		spans = append(spans, anchor, num, ui.Span{Text: " ", Font: family(p), Size: size, Weight: 700, Lang: lang, Color: col})
		for _, r := range runs {
			spans = append(spans, streamSpan(r, col, blurRadius, family(p), lang, size, 700))
		}
	} else {
		spans = []ui.Span{anchor, num, {Text: " " + s, Font: family(p), Size: size, Weight: 700, Lang: lang, Color: col}}
	}
	return ui.RichText(c, spans...).
		TextAlign(Align(p)).TextColor(ui.Color{}).MaxLines(lines).
		DrawObjects(func(pt *ui.Painter, _ int, r ui.Rect) {
			pt.Fill(ui.Rect{X: r.X + r.W + chipPadX, Y: r.Y, W: d, H: d}, SpeakerColor(chip).Alpha(shown), d/2)
		})
}

func balanced(c *ui.Context, text ui.Span, width float32, lines int) float32 {
	one, lineH := c.MeasureText(0, text)
	if one <= width {
		return width
	}
	_, h := c.MeasureText(width, text)
	if n := int(h/lineH + .5); n > lines {
		return width
	}
	lo, hi := one/float32(lines)/2, width
	for hi-lo > .5 {
		mid := (lo + hi) / 2
		if _, mh := c.MeasureText(mid, text); mh > h {
			lo = mid
		} else {
			hi = mid
		}
	}
	return hi
}

var edgeShader = shader.MustCompile(`package main

var Edge vec4   // the edge's color
var Width float // the outline's width, or how far the shadow falls, in DIPs
var Mode int    // 1 an outline, 2 a shadow

func LayerEffect(pos vec2) vec4 {
	text := layerSample(pos)
	a := 0.0
	if Mode == 1 {
		for i := 0; i < 16; i++ {
			t := float(i) * 0.39269908
			d := vec2(cos(t), sin(t)) * Width
			a = max(a, max(layerSample(pos+d).a, layerSample(pos+d*0.5).a))
		}
	} else {
		o := pos - vec2(Width, Width)
		sum := 0.0
		for y := -2; y <= 2; y++ {
			for x := -2; x <= 2; x++ {
				w := exp(-float(x*x+y*y) / 4.5)
				a += w * layerSample(o+vec2(float(x), float(y))*Width*0.45).a
				sum += w
			}
		}
		a = min(1, a/sum*1.8)
		for i := 0; i < 8; i++ {
			t := float(i) * 0.78539816
			a = max(a, 0.45*layerSample(pos+vec2(cos(t), sin(t))*Width*0.6).a)
		}
	}
	return text + vec4(Edge.rgb, 1)*Edge.a*a*(1-text.a)
}
`)

func edgeFor(p prefs.Prefs, size, extra float32) ui.Effect {
	w := max(1.2, size*.06)
	reach := w + 1
	if p.Edge == prefs.EdgeShadow {
		reach = 2*w + 2
	}
	reach += extra
	return gpuOnly{edgeShader.Effect(shader.Options{
		Uniforms:        map[string]any{"Edge": ui.Hex(p.EdgeColor), "Width": w, "Mode": int(p.Edge)},
		MaxSampleOffset: ui.Point{X: reach, Y: reach},
	})}
}

type gpuOnly struct{ shader.Effect }

func (e gpuOnly) PaintEffect(p *ui.Painter, box ui.Rect, content *ui.Bitmap, inset ui.Point) {
	if p.Accelerated() {
		e.Effect.PaintEffect(p, box, content, inset)
		return
	}
	s := p.Scale()
	w, h := content.Size()
	p.ImageRegion(content, ui.Rect{}, ui.Rect{X: box.X - inset.X/s, Y: box.Y - inset.Y/s, W: float32(w) / s, H: float32(h) / s}, ui.ImageOptions{})
}
