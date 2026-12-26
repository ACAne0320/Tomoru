package subtitle

import (
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"tomoru/internal/prefs"
)

func Record(c *ui.Context, e Entry, p prefs.Prefs, k, width float32, older bool) ui.Element {
	align := Align(p)
	now := c.Now()
	animate := !c.Instant() && !c.Preferences().ReduceMotion
	sentence := ui.Column(c.Key(e.Key)).AlignSelf(ui.Stretch).AlignItems(align).Gap(2 * k)
	shown := float32(p.TextOpacity) / 100
	if older {
		shown *= float32(p.OlderOpacity) / 100
	}
	sentence.Opacity(sentence.Animate("fade", shown, 340*time.Millisecond))
	chip := 0
	if p.Speakers && e.Speaker > 0 && e.Many && !e.Pending {
		chip = e.Speaker
	}
	showsSrc := (e.Src != "" || e.Preview != "") && p.Display != prefs.DisplayTgt
	showsTgt := (e.Tgt != "" || e.TgtPreview != "") && p.Display != prefs.DisplaySrc
	srcDim, tgtDim := float32(1), float32(1)
	if e.Pending {
		srcDim = .8
	}
	switch {
	case e.DimTgt():
		tgtDim = .5
	case e.TgtKind == TgtDraft || (e.Pending && !showsSrc):
		tgtDim = .72
	}
	srcStream := ui.Local(sentence, srcStreamKey{}, func() textStream { return textStream{} })
	tgtStream := ui.Local(sentence, tgtStreamKey{}, func() textStream { return textStream{} })
	srcText, srcStable := "", 0
	if showsSrc {
		srcText = e.Src + e.Preview
		srcStable = utf8.RuneCountInString(e.Src)
	}
	srcStream.sync(srcText, srcStable, e.Pending && e.Preview != "", false, e.Pending, e.Pending, now, animate)
	srcRuns, srcAnim, srcVaried, srcBlurred := srcStream.runs(now)
	tgtText, tgtStable := "", 0
	if showsTgt {
		tgtText = e.Tgt + e.TgtPreview
		tgtStable = utf8.RuneCountInString(e.Tgt)
	}
	tgtLive := e.Pending || e.Grows || e.TgtKind == TgtDraft
	tgtStream.sync(tgtText, tgtStable, e.Pending && e.TgtPreview != "", false, tgtLive, e.Pending, now, animate)
	tgtRuns, tgtAnim, tgtVaried, tgtBlurred := tgtStream.runs(now)
	if srcAnim || tgtAnim {
		c.AnimationFrame()
	}
	return sentence.Children(func() {
		srcChip, tgtChip := 0, 0
		switch {
		case chip == 0:
		case showsTgt && (p.TgtFirst || !showsSrc):
			tgtChip = chip
		case showsSrc:
			srcChip = chip
		}
		src := func() {
			if showsSrc {
				if e.Src == "" {
					line(c, p, srcText, e.Lang, float32(p.SrcSize)*k, ui.Hex(p.SrcColor), 0, false, width, srcChip, 1, srcRuns, srcVaried, srcBlurred, e.Pending).Opacity(srcDim)
				} else {
					copyable(c, e.Src, true, ui.Hex(p.SrcColor), float32(p.SrcSize)*k, func() ui.Element {
						return line(c, p, srcText, e.Lang, float32(p.SrcSize)*k, ui.Hex(p.SrcColor), 0, false, width, srcChip, 1, srcRuns, srcVaried, srcBlurred, e.Pending)
					}).Opacity(srcDim)
				}
			}
		}
		tgt := func() {
			if !showsTgt {
				return
			}
			tgtLang := p.Tgt
			if e.TgtKind == TgtNote {
				tgtLang = appLang
			}
			tgtCopy := e.Tgt
			if tgtCopy == "" {
				tgtCopy = e.TgtPreview
			}
			if tgtCopy == "" {
				line(c, p, tgtText, tgtLang, float32(p.TgtSize)*k, ui.Hex(p.TgtColor), 0, false, width, tgtChip, 1, tgtRuns, tgtVaried, tgtBlurred, tgtLive).Opacity(tgtDim)
			} else {
				copyable(c, tgtCopy, false, ui.Hex(p.TgtColor), float32(p.TgtSize)*k, func() ui.Element {
					return line(c, p, tgtText, tgtLang, float32(p.TgtSize)*k, ui.Hex(p.TgtColor), 0, false, width, tgtChip, 1, tgtRuns, tgtVaried, tgtBlurred, tgtLive)
				}).Opacity(tgtDim)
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
}
