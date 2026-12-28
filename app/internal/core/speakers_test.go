package core

import (
	"errors"
	"testing"
	"time"

	"tomoru/internal/models"
)

func TestDiarizerWarmsOnceDownloaded(t *testing.T) {
	c, _, m, _, _ := engineCore(t)
	loads := make(chan struct{}, 4)
	c.deps.ASRPath = func() (string, error) {
		loads <- struct{}{}
		return "", errors.New("no engine in tests")
	}
	m.state = map[string]models.State{models.DiarizerID: models.Downloading}
	c.Changed()
	m.state = nil
	m.ready[models.DiarizerID] = true
	c.Changed()
	c.Changed()
	select {
	case <-loads:
	case <-time.After(5 * time.Second):
		t.Fatal("the diarizer was not loaded once its download finished")
	}
	time.Sleep(100 * time.Millisecond)
	if len(loads) != 0 {
		t.Error("the diarizer was loaded again without a new download")
	}
}

func TestOutdatedRuntimeDownloadedOnceGPUProbed(t *testing.T) {
	c, _, m, _, _ := engineCore(t)
	c.deps.ASRPath = func() (string, error) { return "", errors.New("no engine in tests") }
	known := false
	c.deps.GPU = func() (uint64, bool) { return 0, known }
	m.outdated = map[string]bool{models.DiarizerID: true}
	c.Changed()
	if len(m.asked) != 0 {
		t.Fatal("the runtime was fetched while the GPU probe ran, so its build may be the wrong one")
	}
	known = true
	c.GPUProbed()
	c.Changed()
	if len(m.asked) != 1 || m.asked[0] != models.DiarizerID {
		t.Errorf("downloads asked: %q", m.asked)
	}
}

func TestOutdatedRuntimeDownloadedOnceGPUProbeFails(t *testing.T) {
	c, _, m, _, _ := engineCore(t)
	c.deps.ASRPath = func() (string, error) { return "", errors.New("no engine in tests") }
	c.deps.GPU = func() (uint64, bool) { return 0, false }
	m.outdated = map[string]bool{models.DiarizerID: true}
	c.Changed()
	if len(m.asked) != 0 {
		t.Fatal("the runtime was fetched while the GPU probe ran")
	}
	c.GPUProbed()
	c.Changed()
	if len(m.asked) != 1 || m.asked[0] != models.DiarizerID {
		t.Errorf("downloads asked after the probe failed: %q", m.asked)
	}
	if c.NoGPU() {
		t.Error("a failed probe is taken for a machine without a GPU")
	}
}
