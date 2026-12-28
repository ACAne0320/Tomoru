package core

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"

	"tomoru/internal/atomicfile"
)

type DamagedFiles struct {
	Kept, Stuck []string
}

func (d DamagedFiles) None() bool { return len(d.Kept)+len(d.Stuck) == 0 }

func (c *Core) keepDamaged(path *string, err error, aside func(string) (string, error)) {
	if err == nil {
		return
	}
	kept, err := aside(*path)
	if err != nil {
		log.Println("damaged file left where it is:", err)
		c.stuckFiles = append(c.stuckFiles, *path)
		*path = ""
		return
	}
	log.Println("damaged file kept as", kept)
	c.Prefs.KeptFiles = append(c.Prefs.KeptFiles, kept)
}

func asideAfter(err error) func(string) (string, error) {
	switch {
	case unread(err):
		return atomicfile.MoveAsideNow
	case partlyLoaded(err):
		return atomicfile.CopyAside
	}
	return atomicfile.MoveAside
}

func unread(err error) bool { return errors.As(err, new(*fs.PathError)) }

func partlyLoaded(err error) bool {
	return !unread(err) && !errors.As(err, new(*json.SyntaxError))
}

func (c *Core) TakeDamagedFiles() DamagedFiles {
	d := DamagedFiles{Kept: c.Prefs.KeptFiles, Stuck: c.stuckFiles}
	c.stuckFiles = nil
	if len(d.Kept) > 0 {
		c.Prefs.KeptFiles = nil
		c.SavePrefs()
	}
	return d
}
