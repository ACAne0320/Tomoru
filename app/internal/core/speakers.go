package core

import (
	"log"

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
	bin, err := c.deps.ASRPath()
	if err != nil {
		return nil
	}
	lib, err := diarize.Runtime(c.deps.Models.Dir())
	if err != nil {
		log.Printf("speakers: %v", err)
		return nil
	}
	t, err := diarize.Open(bin, lib, c.deps.Models.Path(models.Diarizer.ID), 0)
	if err != nil {
		log.Printf("speakers: %v", err)
		return nil
	}
	return t
}
