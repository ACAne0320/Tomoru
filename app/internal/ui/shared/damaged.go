package shared

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"tomoru/internal/core"
	"tomoru/internal/ui/kit"
	"tomoru/locales"
)

func DamagedNotice(c *ui.Context, card func(*ui.Context, string, func()) ui.Element, d core.DamagedFiles) {
	notice := func(files []string, text func(string) string) {
		if len(files) == 0 {
			return
		}
		names := make([]string, len(files))
		for i, path := range files {
			names[i] = filepath.Base(path)
		}
		card(c, text(strings.Join(names, ", ")), func() {
			if kit.Button(c, kit.Plain, kit.Small, nil, OnEach(locales.ShowInFinder(), locales.ShowInExplorer(), locales.ShowInFolder())).Clicked() {
				mygo.Shell.ShowItemInFolder(files[0])
			}
		})
	}
	notice(d.Kept, locales.DamagedKept)
	notice(d.Stuck, locales.DamagedStuck)
}
