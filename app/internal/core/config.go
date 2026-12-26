package core

import (
	"encoding/json"
	"log"
	"os"

	"tomoru/internal/prefs"
	"tomoru/internal/scene"
)

type ConfigExport struct {
	Version  int           `json:"version"`
	Settings prefs.Prefs   `json:"settings"`
	Scenes   []scene.Scene `json:"scenes"`
}

func (c *Core) ConfigJSON() (string, error) {
	b, err := json.MarshalIndent(ConfigExport{Version: 1, Settings: c.Prefs, Scenes: c.SceneService.SceneList()}, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b) + "\n", nil
}

func (c *Core) ExportConfig(path, data string) {
	c.work.Go(func() {
		err := os.WriteFile(path, []byte(data), 0o644)
		if err != nil {
			log.Println("config:", err)
		}
		c.work.Post(func() {
			c.finished.add(Finished{What: ConfigExported, Err: err})
			c.changed()
		})
	})
}
