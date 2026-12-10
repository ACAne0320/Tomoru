package models

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemove(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Tomoru Models")
	os.MkdirAll(dir, 0o755)
	withTwo(t, dir)
	os.WriteFile(filepath.Join(dir, "a.gguf.part"), []byte("a"), 0o644)
	if err := Remove(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("the emptied folder stays: %v", err)
	}

	withTwo(t, dir)
	mine := filepath.Join(dir, "notes.txt")
	os.WriteFile(mine, []byte("mine"), 0o644)
	if err := Remove(dir); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || entries[0].Name() != "notes.txt" {
		t.Errorf("after removing, the folder holds %v, want only notes.txt", entries)
	}
}
