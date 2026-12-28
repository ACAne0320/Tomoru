package core

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"tomoru/internal/prefs"
	"tomoru/internal/scene"
	"tomoru/internal/translate"
	"tomoru/internal/usage"
)

var dataFiles = []string{"settings.json", "scenes.json", "stats.json"}

func startIn(t *testing.T, dir string) *Core {
	t.Helper()
	path := filepath.Join(dir, "settings.json")
	p, err := prefs.Load(path, "en")
	c, _ := newCoreWith(t, p, func(d *Deps) {
		d.PrefsPath, d.PrefsErr = path, err
		d.ScenesPath, d.StatsPath = filepath.Join(dir, "scenes.json"), filepath.Join(dir, "stats.json")
	})
	t.Cleanup(c.Shutdown)
	return c
}

func saveEverything(c *Core) {
	c.UpdatePrefs(func(p *prefs.Prefs) { p.Onboarded, p.Shown = true, 5 })
	c.AddScene("Pokémon")
	c.selectionTranslated("cloud", 5, translate.Usage{}, time.Second)
	c.Shutdown()
}

func dataDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	p := prefs.Default("en")
	p.Onboarded, p.Scene, p.Bottom = true, "ff7", 77
	p.Endpoints = []prefs.Endpoint{{ID: "abcd", Name: "mine", URL: "https://x.example/v1", Model: "m"}}
	scenes := []scene.Scene{{Src: "ja", Tgt: "zh"}, {ID: "ff7", Name: "Final Fantasy VII", Src: "ja", Tgt: "zh", Terms: []scene.Term{{Src: "クラウド", Tgt: "克劳德"}}}}
	var l usage.Ledger
	l.Add("2026-12-01", usage.Engines{ASR: "a", MT: "b"}, usage.Counts{Lines: 500})
	if err := errors.Join(prefs.Save(filepath.Join(dir, "settings.json"), p), scene.Save(filepath.Join(dir, "scenes.json"), scenes), l.Save(filepath.Join(dir, "stats.json"))); err != nil {
		t.Fatal(err)
	}
	return dir
}

func readFile(t *testing.T, dir, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func writeFile(t *testing.T, dir, name string, b []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func cutShort(b []byte) []byte { return b[:len(b)*2/3] }

func wrongType(b []byte) []byte {
	b = bytes.Replace(b, []byte(`"Bottom": 77`), []byte(`"Bottom": "77"`), 1)
	b = bytes.Replace(b, []byte(`"Name": "Final Fantasy VII"`), []byte(`"Name": 7`), 1)
	return bytes.Replace(b, []byte(`500`), []byte(`"500"`), 1)
}

func skipWithoutPermissions(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("file permissions don't stop this user")
	}
}

func damagedName(name string) string {
	return name[:len(name)-len(".json")] + ".damaged.json"
}

func TestDamagedFileKept(t *testing.T) {
	for kind, damage := range map[string]func([]byte) []byte{
		"truncated":  cutShort,
		"empty":      func([]byte) []byte { return nil },
		"nul filled": func(b []byte) []byte { return make([]byte, len(b)) },
		"wrong type": wrongType,
		"unreadable": func(b []byte) []byte { return b },
	} {
		for _, name := range dataFiles {
			t.Run(kind+"/"+name, func(t *testing.T) {
				dir := dataDir(t)
				damaged := damage(readFile(t, dir, name))
				writeFile(t, dir, name, damaged)
				kept := filepath.Join(dir, damagedName(name))
				if kind == "unreadable" {
					skipWithoutPermissions(t)
					if err := os.Chmod(filepath.Join(dir, name), 0); err != nil {
						t.Fatal(err)
					}
				}
				c := startIn(t, dir)
				if d := c.TakeDamagedFiles(); !slices.Equal(d.Kept, []string{kept}) || len(d.Stuck) != 0 {
					t.Errorf("told %+v, want %s kept", d, kept)
				}
				saveEverything(c)
				if kind == "unreadable" {
					os.Chmod(kept, 0o600)
				}
				if got := readFile(t, dir, damagedName(name)); !bytes.Equal(got, damaged) {
					t.Errorf("kept %d bytes, want the %d damaged ones", len(got), len(damaged))
				}
				again := startIn(t, dir)
				if d := again.TakeDamagedFiles(); !d.None() {
					t.Errorf("told again: %+v", d)
				}
				if again.Prefs.Shown != 5 || len(again.Scenes) < 2 || len(again.ledger.Days) == 0 {
					t.Errorf("later changes lost: shown %v, %d scenes, %d days", again.Prefs.Shown, len(again.Scenes), len(again.ledger.Days))
				}
			})
		}
	}
}

func TestPartlyLoadedFilesKeepTheRest(t *testing.T) {
	dir := dataDir(t)
	for _, name := range []string{"settings.json", "scenes.json"} {
		writeFile(t, dir, name, wrongType(readFile(t, dir, name)))
	}
	startIn(t, dir).Shutdown()
	c := startIn(t, dir)
	if !c.Prefs.Onboarded || len(c.Prefs.Endpoints) != 1 || c.Prefs.Scene != "ff7" || len(c.Scene().Terms) != 1 {
		t.Errorf("lost what loaded: onboarded %v, %d endpoints, scene %+v", c.Prefs.Onboarded, len(c.Prefs.Endpoints), c.Scene())
	}
	if d := c.TakeDamagedFiles(); len(d.Kept) != 2 {
		t.Errorf("kept %q, want one copy of each", d.Kept)
	}
}

func TestScenesWithABadDateStay(t *testing.T) {
	dir := dataDir(t)
	scenes, err := scene.Load(filepath.Join(dir, "scenes.json"))
	if err != nil {
		t.Fatal(err)
	}
	scenes[1].Terms[0].Added = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	if err := scene.Save(filepath.Join(dir, "scenes.json"), scenes); err != nil {
		t.Fatal(err)
	}
	damaged := bytes.Replace(readFile(t, dir, "scenes.json"), []byte("2026-12-01T00:00:00Z"), []byte("2026-12-01"), 1)
	writeFile(t, dir, "scenes.json", damaged)
	for range 2 {
		c := startIn(t, dir)
		if len(c.Scenes) != 2 || c.Prefs.Scene != "ff7" {
			t.Errorf("%d scenes, %q in use", len(c.Scenes), c.Prefs.Scene)
		}
		c.Shutdown()
	}
	if got := readFile(t, dir, "scenes.damaged.json"); !bytes.Equal(got, damaged) {
		t.Errorf("kept %q", got)
	}
}

func TestUnreadFileThatClearsIsNotMoved(t *testing.T) {
	dir := dataDir(t)
	healthy := readFile(t, dir, "scenes.json")
	release := holdInPlace(t, dir, "scenes.json")
	c, _ := newCore(t)
	path := filepath.Join(dir, "scenes.json")
	unread := &fs.PathError{Op: "open", Path: path, Err: fs.ErrPermission}
	cleared := time.AfterFunc(100*time.Millisecond, release)
	c.keepDamaged(&path, unread, asideAfter(unread))
	if cleared.Stop() {
		release()
	}
	if got := readFile(t, dir, "scenes.json"); !bytes.Equal(got, healthy) || path != "" {
		t.Errorf("a file that was only held was moved, saving to %q", path)
	}
}

func TestEarlierDamagedFileStays(t *testing.T) {
	dir := dataDir(t)
	for _, name := range dataFiles {
		first := cutShort(readFile(t, dir, name))
		writeFile(t, dir, name, first)
		startIn(t, dir).Shutdown()
		second := []byte("{ second " + name)
		writeFile(t, dir, name, second)
		startIn(t, dir).Shutdown()
		if got := readFile(t, dir, damagedName(name)); !bytes.Equal(got, first) {
			t.Errorf("%s: the first kept file is now %q", name, got)
		}
		if got := readFile(t, dir, name[:len(name)-len(".json")]+".damaged-2.json"); !bytes.Equal(got, second) {
			t.Errorf("%s: the second kept file is %q", name, got)
		}
	}
}

func TestDamagedFileThatCannotMoveIsNotWritten(t *testing.T) {
	for _, name := range dataFiles {
		t.Run(name, func(t *testing.T) {
			dir := dataDir(t)
			damaged := cutShort(readFile(t, dir, name))
			writeFile(t, dir, name, damaged)
			release := holdInPlace(t, dir, name)
			c := startIn(t, dir)
			release()
			path := filepath.Join(dir, name)
			if d := c.TakeDamagedFiles(); !slices.Equal(d.Stuck, []string{path}) || len(d.Kept) != 0 {
				t.Errorf("told %+v, want %s stuck", d, path)
			}
			saveEverything(c)
			if got := readFile(t, dir, name); !bytes.Equal(got, damaged) {
				t.Errorf("written over: %q", got)
			}
			if d := startIn(t, dir).TakeDamagedFiles(); len(d.Kept) != 1 || len(d.Stuck) != 0 {
				t.Errorf("once it can move: %+v", d)
			}
		})
	}
}

func holdInPlace(t *testing.T, dir, name string) (release func()) {
	t.Helper()
	if runtime.GOOS == "windows" {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return func() { f.Close() }
	}
	skipWithoutPermissions(t)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	release = func() { os.Chmod(dir, 0o700) }
	t.Cleanup(release)
	return release
}

func TestSeveralDamagedFilesToldTogetherOnceSeen(t *testing.T) {
	dir := dataDir(t)
	for _, name := range dataFiles {
		writeFile(t, dir, name, nil)
	}
	startIn(t, dir).Shutdown()
	unseen := startIn(t, dir)
	if d := unseen.TakeDamagedFiles(); len(d.Kept) != 3 {
		t.Errorf("a start later, unseen: %+v", d)
	}
	unseen.Shutdown()
	if d := startIn(t, dir).TakeDamagedFiles(); !d.None() {
		t.Errorf("told again after it was seen: %+v", d)
	}
}

func TestMissingAndHealthyFilesKeepNothing(t *testing.T) {
	for what, dir := range map[string]string{"missing": t.TempDir(), "healthy": dataDir(t)} {
		c := startIn(t, dir)
		if d := c.TakeDamagedFiles(); !d.None() {
			t.Errorf("%s: %+v", what, d)
		}
		saveEverything(c)
		if kept, _ := fs.Glob(os.DirFS(dir), "*damaged*"); len(kept) != 0 {
			t.Errorf("%s: kept %q", what, kept)
		}
	}
}
