package settings

import "github.com/egoist/mygo/ui"

func stillTester(view func(*ui.Context), w, h int) *ui.Tester {
	return ui.NewTesterWith(view, w, h, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
}
