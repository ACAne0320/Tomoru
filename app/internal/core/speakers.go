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
	if c.deps.Models.Status(models.DiarizerID).State != models.Ready {
		return nil
	}
	lib := c.deps.Models.LibDir(models.DiarizerID)
	if lib == "" {
		return nil
	}
	path := c.deps.Models.Path(models.DiarizerID)
	return diarize.StartLate(func() (*diarize.Tracker, error) {
		bin, err := c.deps.ASRPath()
		if err != nil {
			return nil, err
		}
		return diarize.Open(bin, lib, path, 0)
	})
}

func (c *Core) useSpeakers() {
	if !c.Running {
		return
	}
	want := c.Prefs.Speakers && c.speakerModel()
	if want == c.speakers {
		return
	}
	c.Start()
}

func (c *Core) speakerModel() bool {
	return c.deps.Models != nil && c.deps.Models.LibDir(models.DiarizerID) != "" &&
		c.deps.Models.Status(models.DiarizerID).State == models.Ready
}

func (c *Core) SetSpeakers(on bool) {
	if c.Prefs.Speakers == on {
		return
	}
	c.Prefs.Speakers = on
	c.useSpeakers()
	c.settingsChanged()
}
