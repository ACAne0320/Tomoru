package settings

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"tomoru/internal/core"
	"tomoru/internal/core/coretest"
	"tomoru/internal/models"
	"tomoru/internal/ui/shared"
	"tomoru/locales"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func offline(*http.Request) (*http.Response, error) { return nil, errors.New("no network") }

func stopsAfter(sent int, size int64) transport {
	return func(r *http.Request) (*http.Response, error) {
		pr, pw := io.Pipe()
		go func() {
			pw.Write(make([]byte, sent))
			<-r.Context().Done()
			pw.CloseWithError(context.Canceled)
		}()
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: pr, ContentLength: size, Request: r}, nil
	}
}

func speakersSettings(m core.Models) *Settings {
	k := coretest.NewWith(func(d *core.Deps) { d.Models = m })
	k.Prefs.ASR = "sensevoice-small"
	s := New(k, &coretest.Nav{})
	s.Tab = "engines"
	return s
}

func speakersPage(t *testing.T, outdated bool, net transport) (*ui.Tester, *models.Manager) {
	t.Helper()
	if !models.Diarized() {
		t.Skip("no speaker runtime for this platform")
	}
	dir := t.TempDir()
	if outdated {
		mod := models.Diarizer(false)
		if err := os.MkdirAll(filepath.Join(dir, mod.Dir, "lib"), 0o755); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dir, mod.Dir, mod.Files[0].Name))
		if err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(f.Truncate(mod.Files[0].Size), f.Close()); err != nil {
			t.Fatal(err)
		}
	}
	m := models.NewManagerContext(t.Context(), dir, models.HuggingFaceFirst, nil, models.WithClient(&http.Client{Transport: net}))
	t.Cleanup(m.Close)
	s := speakersSettings(m)
	tt := ui.NewTester(s.View, Width, 1900)
	tt.Frame()
	return tt, m
}

func until(t *testing.T, m *models.Manager, ok func(models.Status) bool) models.Status {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if st := m.Status(models.DiarizerID); ok(st) {
			return st
		}
	}
	t.Fatalf("still %+v", m.Status(models.DiarizerID))
	return models.Status{}
}

func speakersShow(t *testing.T, tt *ui.Tester, texts ...string) {
	t.Helper()
	tt.Frame()
	for _, s := range texts {
		if !tt.HasText(s) {
			t.Errorf("%q is not on the card: %q", s, tt.Texts())
		}
	}
	if full := locales.SpeakersNeedModel(shared.Size(models.Diarizer(false).Size)); tt.HasText(full) && !slices.Contains(texts, full) {
		t.Errorf("the card asks for the whole model: %q", full)
	}
}

func TestSpeakersFreshInstall(t *testing.T) {
	tt, _ := speakersPage(t, false, offline)
	speakersShow(t, tt, locales.SpeakersNeedModel(shared.Size(models.Diarizer(false).Size)), locales.DownloadModel())
}

func TestSpeakersUpdateNotStarted(t *testing.T) {
	tt, _ := speakersPage(t, true, offline)
	speakersShow(t, tt, locales.SpeakersNeedUpdate(shared.Size(models.Diarizer(false).Archive.Size)), locales.DownloadModel())
}

func TestSpeakersUpdateFailed(t *testing.T) {
	tt, m := speakersPage(t, true, offline)
	m.Download(models.DiarizerID)
	st := until(t, m, func(st models.Status) bool { return st.Err != nil })
	speakersShow(t, tt, locales.SpeakersNeedUpdate(shared.Size(models.Diarizer(false).Archive.Size)), shared.DownloadError(st.Err), locales.Retry())
}

func TestSpeakersUpdateCancelled(t *testing.T) {
	size, sent := models.Diarizer(false).Archive.Size, 3<<20
	tt, m := speakersPage(t, true, stopsAfter(sent, size))
	m.Download(models.DiarizerID)
	until(t, m, func(models.Status) bool {
		part, _ := filepath.Glob(filepath.Join(m.Dir(), models.Diarizer(false).Dir, "*.part"))
		if len(part) != 1 {
			return false
		}
		fi, err := os.Stat(part[0])
		return err == nil && fi.Size() == int64(sent)
	})
	until(t, m, func(st models.Status) bool {
		tt.Frame()
		return st.Done <= int64(sent) && tt.HasText(locales.Downloading(shared.Size(st.Done), shared.Size(size)))
	})
	speakersShow(t, tt, locales.SpeakersNeedUpdate(shared.Size(size)))
	if err := tt.Click(locales.Cancel()); err != nil {
		t.Fatal(err)
	}
	until(t, m, func(st models.Status) bool { return st.State == models.Missing })
	speakersShow(t, tt, locales.SpeakersNeedUpdate(shared.Size(size-int64(sent))), locales.DownloadResume())
}

func TestSpeakersUpdateFits(t *testing.T) {
	if !models.Diarized() {
		t.Skip("no speaker runtime for this platform")
	}
	t.Cleanup(func() { i18n.SetLocaleFunc(nil) })
	st := map[string]models.Status{models.DiarizerID: {Total: 21 << 20, Done: 1 << 20, Update: true, Err: models.ErrChecksum}}
	s := speakersSettings(&coretest.Models{St: st})
	for _, lang := range []string{"en", "ja", "ko", "zh-Hans", "zh-Hant"} {
		i18n.SetLocaleFunc(func() string { return lang })
		tt := ui.NewTester(s.View, MinWidth, 1900)
		tt.Frame()
		note, ok := tt.Find(locales.SpeakersNeedUpdate(shared.Size(20 << 20)))
		button, found := tt.Find(locales.DownloadResume())
		if !ok || !found {
			t.Fatalf("%s: %q", lang, strings.Join(tt.Texts(), " | "))
		}
		if note.X+note.W > button.X || button.X+button.W > MinWidth || note.H > 40 {
			t.Errorf("%s: the note %+v doesn't fit beside the button %+v", lang, note, button)
		}
	}
}
