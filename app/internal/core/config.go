package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"slices"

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

func ParseConfig(data string) (ConfigExport, error) {
	var cfg ConfigExport
	if err := json.Unmarshal([]byte(data), &cfg); err != nil {
		return ConfigExport{}, err
	}
	if cfg.Version != 1 {
		return ConfigExport{}, fmt.Errorf("unsupported config version %d", cfg.Version)
	}
	if cfg.Settings.Src == "" || cfg.Settings.Tgt == "" {
		return ConfigExport{}, errors.New("the config has no languages")
	}
	return cfg, nil
}

func configScenes(in []scene.Scene) []scene.Scene {
	out := scene.Clone(in)
	if i := slices.IndexFunc(out, func(s scene.Scene) bool { return s.ID == scene.GeneralID }); i < 0 {
		out = slices.Insert(out, 0, scene.Scene{})
	} else if i > 0 {
		general := out[i]
		out = append(slices.Delete(out, i, i+1), scene.Scene{})
		copy(out[1:], out[:len(out)-1])
		out[0] = general
	}
	return out
}

func (c *Core) ImportConfig(data string) error {
	cfg, err := ParseConfig(data)
	if err != nil {
		return err
	}
	scenes := configScenes(cfg.Scenes)
	if !slices.ContainsFunc(scenes, func(s scene.Scene) bool { return s.ID == cfg.Settings.Scene }) {
		cfg.Settings.Scene = scene.GeneralID
	}
	c.SceneService.Scenes = scenes
	c.SceneService.activate(cfg.Settings.Scene)
	c.Prefs.Scene = cfg.Settings.Scene
	c.UpdatePrefs(func(p *prefs.Prefs) { *p = cfg.Settings })
	c.settingsChanged()
	return nil
}
