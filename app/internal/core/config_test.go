package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tomoru/internal/prefs"
	"tomoru/internal/scene"
)

func TestConfigJSON(t *testing.T) {
	c, _ := newCore(t)
	c.UpdatePrefs(func(p *prefs.Prefs) { p.Style = prefs.StyleImmersive })
	c.SceneService.Scenes[0].Name = "Everyday"
	c.AddScene("Meeting")
	text, err := c.ConfigJSON()
	if err != nil {
		t.Fatal(err)
	}
	var got ConfigExport
	if err := json.Unmarshal([]byte(text), &got); err != nil {
		t.Fatal(err)
	}
	if got.Version != 1 || got.Settings.Style != prefs.StyleImmersive || len(got.Scenes) < 2 || got.Scenes[0].Name != "Everyday" {
		t.Errorf("exported %+v", got)
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(text), &raw); err != nil || raw["settings"] == nil || raw["scenes"] == nil {
		t.Errorf("json %s, %v", text, err)
	}
}

func TestExportConfigWritesAndReports(t *testing.T) {
	c, f := newCore(t)
	path := filepath.Join(t.TempDir(), "tomoru-config.json")
	data, err := c.ConfigJSON()
	if err != nil {
		t.Fatal(err)
	}
	c.ExportConfig(path, data)
	f.flush(t, 1)
	got := c.TakeFinished()
	if len(got) != 1 || got[0].What != ConfigExported || got[0].Err != nil {
		t.Fatalf("finished %+v", got)
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != data {
		t.Errorf("wrote %q, %v", b, err)
	}
	var export ConfigExport
	if err := json.Unmarshal(b, &export); err != nil || export.Settings.Style != c.Prefs.Style {
		t.Errorf("written %+v, %v", export, err)
	}
}

func TestImportConfig(t *testing.T) {
	src, _ := newCore(t)
	src.UpdatePrefs(func(p *prefs.Prefs) { p.Style, p.BoxOpacity, p.Tgt = prefs.StyleImmersive, 33, "ja" })
	src.SceneService.Scenes[0].Name = "Everyday"
	id := src.AddScene("Meeting")
	src.UpdatePrefs(func(p *prefs.Prefs) { p.Scene = id })
	data, err := src.ConfigJSON()
	if err != nil {
		t.Fatal(err)
	}
	dst, _ := newCore(t)
	if err := dst.ImportConfig(data); err != nil {
		t.Fatal(err)
	}
	if dst.Prefs.Style != prefs.StyleImmersive || dst.Prefs.BoxOpacity != 33 || dst.Prefs.Tgt != "ja" {
		t.Errorf("settings after import: %+v", dst.Prefs)
	}
	if dst.Prefs.Scene != id || dst.Scene().Name != "Meeting" {
		t.Errorf("scene after import: %q, %+v", dst.Prefs.Scene, dst.Scene())
	}
	if got := dst.SceneService.SceneList(); len(got) != 2 || got[0].Name != "Everyday" || got[1].Name != "Meeting" {
		t.Errorf("scenes after import: %+v", got)
	}
	bad := strings.Replace(data, `"version": 1`, `"version": 2`, 1)
	if err := dst.ImportConfig(bad); err == nil {
		t.Error("version 2 imported")
	}
	if dst.Prefs.Style != prefs.StyleImmersive {
		t.Error("a failed import changed the settings")
	}
}

func TestConfigScenesPutGeneralFirst(t *testing.T) {
	got := configScenes([]scene.Scene{{ID: "one"}, {ID: scene.GeneralID, Name: "general"}})
	if len(got) != 2 || got[0].ID != scene.GeneralID || got[1].ID != "one" {
		t.Errorf("scenes %+v", got)
	}
	if got := configScenes(nil); len(got) != 1 || got[0].ID != scene.GeneralID {
		t.Errorf("no scenes: %+v", got)
	}
}
