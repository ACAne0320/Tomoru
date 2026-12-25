package settings

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"

	"tomoru/internal/history"
)

func TestHistoryGlyphsFollowTheLanguage(t *testing.T) {
	const s = "直接、海の骨"
	draw := func(view func(c *ui.Context)) []byte {
		tt := ui.NewTester(view, 200, 60)
		tt.SetLocale("zh-Hans")
		tt.SetScale(2)
		tt.Frame()
		return tt.Image().Pix
	}
	said := func(e history.Entry, h history.Head) []byte {
		return draw(func(c *ui.Context) { line(c, e, nil, h) })
	}
	plain := func(tag string) []byte {
		return draw(func(c *ui.Context) { ui.Text(c, s).Lang(tag) })
	}
	if bytes.Equal(plain("ja"), plain("zh")) {
		t.Skip("the fonts here draw Japanese and Chinese alike")
	}
	ja := said(history.Entry{Src: s, Tgt: "a"}, history.Head{Src: "ja", Tgt: "en"})
	if bytes.Equal(ja, said(history.Entry{Src: s, Tgt: "a"}, history.Head{Src: "zh", Tgt: "en"})) {
		t.Error("a Japanese session is drawn with Chinese glyphs")
	}
	if !bytes.Equal(ja, said(history.Entry{Src: s, HeardLang: "ja", Tgt: "a"}, history.Head{Src: "auto", Tgt: "en"})) {
		t.Error("the language heard in an automatic session is not used")
	}
	if bytes.Equal(said(history.Entry{Src: "a", Tgt: s}, history.Head{Src: "en", Tgt: "ja"}), said(history.Entry{Src: "a", Tgt: s}, history.Head{Src: "en", Tgt: "zh"})) {
		t.Error("a translation into Japanese is drawn with Chinese glyphs")
	}
}
