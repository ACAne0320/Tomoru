package core

import (
	"tomoru/internal/asr/batch"
	"tomoru/internal/asr/diarize"
	"tomoru/internal/models"
	"tomoru/internal/prefs"
)

func (c *Core) speakerTurns(p prefs.Prefs) batch.Turns {
	if !p.Speakers || c.deps.Models == nil {
		return nil
	}
	if c.deps.Models.Status(models.Diarizer.ID).State != models.Ready {
		return nil
	}
	path := c.deps.Models.Path(models.Diarizer.ID)
	dir := c.deps.Models.Dir()
	return diarize.StartLate(func() (*diarize.Tracker, error) {
		bin, err := c.deps.ASRPath()
		if err != nil {
			return nil, err
		}
		lib, err := diarize.Runtime(dir)
		if err != nil {
			return nil, err
		}
		return diarize.Open(bin, lib, path, 0)
	})
}
