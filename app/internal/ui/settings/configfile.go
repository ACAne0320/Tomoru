package settings

import (
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"tomoru/internal/core"
	"tomoru/internal/ui/kit"
	"tomoru/locales"
)

func (s *Settings) importConfig(c *ui.Context) {
	e := &s.historyEdit
	dir := e.exportDir
	if dir == "" {
		dir, _ = mygo.App.Path(mygo.PathDownloads)
	}
	opts := mygo.OpenDialogOptions{Parent: mygo.FocusedWindow(), DefaultPath: dir,
		Filters: []mygo.FileFilter{{Name: locales.ExportConfigType(), Extensions: []string{"json"}}}}
	go func() {
		paths, err := mygo.Dialog.Open(opts)
		if err != nil {
			log.Println("import:", err)
			return
		}
		if len(paths) == 0 {
			return
		}
		path := paths[0]
		b, err := os.ReadFile(path)
		if err != nil {
			mygo.RunOnMain(func() { c.Toast(locales.ImportConfigFailed(err.Error())) })
			return
		}
		if _, err := core.ParseConfig(string(b)); err != nil {
			mygo.RunOnMain(func() { c.Toast(locales.ImportConfigFailed(err.Error())) })
			return
		}
		mygo.RunOnMain(func() {
			s.askKind(locales.ImportConfigAsk(), locales.ImportConfigReplace(), locales.Save(), kit.Primary, func(c *ui.Context) {
				if err := s.core.ImportConfig(string(b)); err != nil {
					c.Toast(locales.ImportConfigFailed(err.Error()))
					return
				}
				p := s.core.Preferences()
				s.nav.SetAppearance(p.Appearance)
				mygo.App.SetLocale(p.UILang)
				e.exportDir = filepath.Dir(path)
				c.Toast(locales.ImportConfigDone())
			})
		})
	}()
}
