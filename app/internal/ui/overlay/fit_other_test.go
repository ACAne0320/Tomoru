//go:build !darwin && !linux

package overlay

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestNeverCoversScreen(t *testing.T) {
	screen := mygo.Rectangle{Width: 1920, Height: 1080}
	for _, area := range []mygo.Rectangle{screen, {Width: 1920, Height: 1032}} {
		o := &Overlay{area: area}
		if got := o.whole(); got.X+got.Width >= screen.X+screen.Width {
			t.Errorf("work area %+v: the window %+v is as wide as the screen, so Windows takes it for a full-screen app", area, got)
		}
	}
}
