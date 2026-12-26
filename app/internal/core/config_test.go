package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"tomoru/internal/prefs"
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
