package kit

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"tomoru/internal/ui/assets"
)

func TestNumbers(t *testing.T) {
	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567", -12345: "-12,345"} {
		if got := Count(n); got != want {
			t.Errorf("Count(%d) = %q, want %q", n, got, want)
		}
	}
	for d, want := range map[time.Duration]string{620 * time.Millisecond: "0.62", 1340 * time.Millisecond: "1.3", 12 * time.Second: "12.0"} {
		if got := SecondsValue(d); got != want {
			t.Errorf("SecondsValue(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestNoticeCard(t *testing.T) {
	for _, card := range []func(*ui.Context, string, func()) ui.Element{NoticeCard, CompactNoticeCard} {
		noticeInline(t, card)
	}
}

func noticeInline(t *testing.T, card func(*ui.Context, string, func()) ui.Element) {
	t.Helper()
	clicks := 0
	view := func(c *ui.Context) {
		Paper(c)
		ui.Column(c).Fill().Background(Colors(c).Paper).Padding(Space(4)).Children(func() {
			card(c, "On-device recognition stopped.", func() {
				if Button(c, Plain, Small, assets.Reset, "Try again").Clicked() {
					clicks++
				}
			})
		})
	}
	tt := ui.NewTester(view, 340, 120)
	msg, ok := tt.Find("On-device recognition stopped.")
	if !ok {
		t.Fatalf("no notice text: %q", tt.Texts())
	}
	btn, ok := tt.Find("Try again")
	if !ok {
		t.Fatalf("no action button: %q", tt.Texts())
	}
	if btn.Y >= msg.Y+msg.H || msg.Y >= btn.Y+btn.H {
		t.Errorf("action %+v did not stay inline with text %+v", btn, msg)
	}
	if err := tt.Click("Try again"); err != nil || clicks != 1 {
		t.Errorf("click action: %v, clicks %d", err, clicks)
	}
}

func TestOffGlyph(t *testing.T) {
	darkest := func(off bool) (uint8, *ui.Tester) {
		tt := ui.NewTester(func(c *ui.Context) {
			Paper(c)
			ui.Box(c).Fill().Background(Colors(c).Paper).Center().Children(func() {
				Off(c, IconButton(c, Plain, Small, assets.Swap, "Swap"), off)
			})
		}, 48, 48)
		tt.Advance(time.Second)
		tt.Frame()
		img := tt.Image()
		low := uint8(255)
		for i := 0; i < len(img.Pix); i += 4 {
			low = min(low, img.Pix[i], img.Pix[i+1], img.Pix[i+2])
		}
		return low, tt
	}
	on, _ := darkest(false)
	off, tt := darkest(true)
	if int(off) < int(on)+40 {
		t.Fatalf("a disabled button's glyph is as dark as an enabled one's: %d vs %d", off, on)
	}
	before := tt.Image()
	tt.Move(24, 24)
	tt.Advance(180 * time.Millisecond)
	tt.Frame()
	if !slices.Equal(before.Pix, tt.Image().Pix) {
		t.Fatal("a disabled button's glyph moves on hover")
	}
}
