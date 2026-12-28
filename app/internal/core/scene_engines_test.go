package core

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"tomoru/internal/asr"
	"tomoru/internal/engine"
	"tomoru/internal/lang"
	"tomoru/internal/prefs"
	"tomoru/internal/scene"
	"tomoru/internal/translate"
	"tomoru/internal/usage"
)

func sceneEngineCore(t *testing.T) (*Core, *fake, *fakeModels) {
	c, f, m, _, _ := engineCore(t)
	c.deps.ScenesPath = saveIn(t, c, "scenes.json")
	c.deps.ASRPath = func() (string, error) { return "/asr", nil }
	c.useGlossary()
	return c, f, m
}

func TestSceneEnginesFollowDefault(t *testing.T) {
	c, _, m := sceneEngineCore(t)
	id := c.AddScene("FF7")
	c.SetScene(id)
	if c.Active(MT) != "cloud" || c.Active(ASR) != c.Prefs.ASR || c.SceneEngine(id, MT) != "" {
		t.Fatalf("follows the default: %q %q", c.Active(ASR), c.Active(MT))
	}
	m.ready["local-2b"] = true
	c.SetEngine("local-2b")
	if c.Active(MT) != "local-2b" || c.SceneActive("", MT) != "local-2b" {
		t.Errorf("the default changed: %q %q", c.Active(MT), c.SceneActive("", MT))
	}
}

func TestSceneEngineOverride(t *testing.T) {
	c, f, m := sceneEngineCore(t)
	m.ready["local-2b"] = true
	id := c.AddScene("FF7")
	c.SetSceneEngine(id, MT, "local-2b")
	c.SetSceneEngine(id, MT, "gone")
	if c.SceneEngine(id, MT) != "local-2b" || c.Active(MT) != "cloud" || c.SceneActive(id, MT) != "local-2b" {
		t.Fatalf("scene %q, active %q", c.SceneEngine(id, MT), c.Active(MT))
	}
	c.Start()
	f.flush(t, 1)
	c.SetScene(id)
	f.flush(t, 1)
	ep, _ := f.sessions[1].cfg.Translator.(*translate.Endpoint)
	if len(f.sessions) != 2 || c.runEngines.MT != "local-2b" || ep == nil || ep.URL != "http://127.0.0.1:1234" {
		t.Fatalf("switched to the scene: %d sessions, %q, %+v", len(f.sessions), c.runEngines.MT, ep)
	}
	c.SetEngine("cloud-9b")
	if len(f.sessions) != 2 || c.Active(MT) != "local-2b" {
		t.Errorf("a new default restarted the scene's own: %d sessions, %q", len(f.sessions), c.Active(MT))
	}
	c.SetScene("")
	f.flush(t, 1)
	if len(f.sessions) != 3 || c.runEngines.MT != "cloud-9b" {
		t.Errorf("back to general: %d sessions, %q", len(f.sessions), c.runEngines.MT)
	}
	c.SetSceneEngine(id, MT, "")
	if c.SceneActive(id, MT) != "cloud-9b" || len(f.sessions) != 3 {
		t.Errorf("follows again: %q, %d sessions", c.SceneActive(id, MT), len(f.sessions))
	}
}

const said = "クラウド"

var speech = bytes.Repeat([]byte{1, 2}, 16000)

func defaultCloud(t *testing.T, c *Core) *atomic.Int32 {
	t.Helper()
	var got atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		if b, _ := io.ReadAll(r.Body); bytes.Contains(b, []byte(said)) || bytes.Contains(b, speech[:8]) {
			got.Add(1)
		}
	}))
	t.Cleanup(srv.Close)
	c.SetEngine(prefs.EndpointEngine(c.SaveEndpoint(prefs.Endpoint{Name: "Default", URL: srv.URL, Model: "m"}, "")))
	c.SaveAPI(prefs.Service{ID: OpenAI, URL: srv.URL, Model: "gpt-transcribe"}, "")
	if !c.Use(ASR, OpenAI) {
		t.Fatal("no default recognition")
	}
	return &got
}

func say(t *testing.T, f *fake) {
	t.Helper()
	if len(f.sessions) == 0 || f.sessions[len(f.sessions)-1].stopped {
		return
	}
	cfg := f.sessions[len(f.sessions)-1].cfg
	if tr := cfg.Translator; tr != nil {
		tr.Translate(context.Background(), translate.Request{Src: "ja", Tgt: "en", Text: said}, nil)
	}
	if cfg.Recognize != nil {
		if r, err := cfg.Recognize("ja", func(engine.Event) {}); err == nil {
			voice, pcm := r.(asr.VoiceHearer), base64.StdEncoding.EncodeToString(speech)
			voice.Voice(engine.Event{Type: engine.EventVoice, On: true})
			r.Audio(engine.Event{Type: engine.EventAudio, PCM: pcm})
			voice.Voice(engine.Event{Type: engine.EventVoice, T: 1})
			r.Stop()
			<-r.Done()
		}
	}
}

func TestSceneEngineCannotRun(t *testing.T) {
	for _, tc := range []struct {
		name string
		kind Kind
		id   string
		want error
	}{
		{"translation model missing", MT, "local-2b", ErrModelMissing},
		{"recognition model missing", ASR, "sensevoice-small", ErrASRMissing},
		{"served recognition model missing", ASR, "qwen3-asr-0.6b", ErrASRMissing},
		{"API deleted", MT, prefs.EndpointEngine("gone"), ErrNoEndpoint},
		{"translation key missing", MT, HyMTCloud, ErrMTCloudKey},
		{"recognition key missing", ASR, QwenCloud, ErrASRCloudKey},
		{"translation no longer offered", MT, "hy-mt2-7b", ErrNoEngine},
		{"unknown translation", MT, "local-900b", ErrNoEngine},
		{"unknown recognition", ASR, "hearsay", ErrNoEngine},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, f, _ := sceneEngineCore(t)
			sent := defaultCloud(t, c)
			id := c.AddScene("FF7")
			c.UpdateScene(id, func(sc *scene.Scene) {
				if tc.kind == ASR {
					sc.ASR = tc.id
				} else {
					sc.MT = tc.id
				}
			})
			told := func(when string) {
				t.Helper()
				if c.Running {
					f.flush(t, 1)
				}
				if c.Running || !errors.Is(c.Err, tc.want) || c.Active(tc.kind) != tc.id {
					t.Errorf("%s: running %v, err %v, uses %q", when, c.Running, c.Err, c.Active(tc.kind))
				}
				var failed EngineError
				if errors.As(c.Err, &failed); tc.want != ErrNoEndpoint && failed.ID != tc.id {
					t.Errorf("%s: blames %q, not %q", when, failed.ID, tc.id)
				}
			}
			c.AddTerm(id, scene.Term{Src: said, Tgt: "Cloud"})
			c.SetScene(id)
			c.Start()
			told("start")
			say(t, f)
			c.SetScene("")
			c.Start()
			f.flush(t, 1)
			if !c.Running || c.runEngines.ASR != OpenAI || c.runEngines.MT != c.Prefs.MT {
				t.Fatalf("a scene with none of its own: running %v, err %v, ran %+v", c.Running, c.Err, c.runEngines)
			}
			c.SetScene(id)
			told("switching")
			say(t, f)
			if tc.kind == MT {
				c.LookUpText(said)
				if c.Lookup.Running || !errors.Is(c.Lookup.Err, tc.want) || c.Lookup.Via != tc.id {
					t.Errorf("selection: %+v", c.Lookup)
				}
				c.deps.HistoryDir = t.TempDir()
				c.Retranslate([]string{keepSession(t, c.deps.HistoryDir, id, time.Now(), said)}, id, id)
				f.until(t, func() bool { return c.Retranslating.Finished })
				if r := c.Retranslating; !errors.Is(r.Err, tc.want) {
					t.Errorf("retranslating: %+v", r)
				}
			}
			if n := sent.Load(); n != 0 {
				t.Errorf("the default was sent it %d times", n)
			}
		})
	}
}

func TestSceneModelDeletedWhileRunning(t *testing.T) {
	for id, want := range map[string]error{"local-2b": ErrModelMissing, "sensevoice-small": ErrASRMissing} {
		t.Run(id, func(t *testing.T) {
			c, f, m := sceneEngineCore(t)
			sent := defaultCloud(t, c)
			m.ready["local-2b"], m.ready["sensevoice-small"] = true, true
			sc := c.AddScene("FF7")
			c.SetScene(sc)
			c.SetSceneEngine(sc, MT, "local-2b")
			c.SetSceneEngine(sc, ASR, "sensevoice-small")
			if !slices.Equal(c.SourceLangs(), c.spoken("sensevoice-small")) || !slices.Equal(c.SceneSourceLangs(sc), c.SourceLangs()) {
				t.Errorf("languages of the scene's recognition: %v", c.SourceLangs())
			}
			c.Start()
			f.flush(t, 1)
			own := usage.Engines{ASR: "sensevoice-small", MT: "local-2b"}
			if c.runEngines != own {
				t.Fatalf("ran %+v", c.runEngines)
			}
			c.DeleteModel(id)
			say(t, f)
			if c.Running || !errors.Is(c.Err, want) || !f.sessions[0].stopped || len(f.sessions) != 1 {
				t.Errorf("deleted: running %v, err %v, %d sessions", c.Running, c.Err, len(f.sessions))
			}
			if c.SceneEngine(sc, MT) != "local-2b" || c.SceneEngine(sc, ASR) != "sensevoice-small" {
				t.Errorf("the choice changed: %q, %q", c.SceneEngine(sc, MT), c.SceneEngine(sc, ASR))
			}
			c.Download(id)
			c.Start()
			f.flush(t, 1)
			if !c.Running || c.Err != nil || c.runEngines != own {
				t.Errorf("downloaded again: running %v, err %v, ran %+v", c.Running, c.Err, c.runEngines)
			}
			if n := sent.Load(); n != 0 {
				t.Errorf("the default was sent it %d times", n)
			}
		})
	}
}

func TestSceneEngineFailureFreesModels(t *testing.T) {
	c, f, m, srv, _ := engineCore(t)
	asrSrv := &fakeServer{}
	c.deps.ASRServer, c.EngineService.asrServer = asrSrv, asrSrv
	m.ready["qwen3-asr-1.7b"], m.ready["local-2b"] = true, true
	c.Choose(ASR, "qwen3-asr-1.7b")
	c.SetEngine("local-2b")
	id := c.AddScene("FF7")
	for _, tc := range []struct {
		engine string
		want   error
	}{{"local-9b", ErrModelMissing}, {HyMTCloud, ErrMTCloudKey}} {
		c.UpdateScene(id, func(sc *scene.Scene) { sc.MT = tc.engine })
		c.SetScene("")
		c.Start()
		f.flush(t, 1)
		mt, asr := srv.releases, asrSrv.releases
		c.SetScene(id)
		if c.Running || !errors.Is(c.Err, tc.want) || srv.releases == mt || asrSrv.releases == asr {
			t.Errorf("%s: running %v, err %v, translation's server freed %d times, recognition's %d", tc.engine, c.Running, c.Err, srv.releases-mt, asrSrv.releases-asr)
		}
	}
	c.SaveAPI(prefs.Service{ID: HyMTCloud}, "sk-1")
	c.EngineService.deleteKey(apiKey(HyMTCloud))
	c.SetScene("")
	c.Start()
	f.flush(t, 1)
	c.SetScene(id)
	mt, asr := srv.releases, asrSrv.releases
	f.flush(t, 1)
	if c.Running || !errors.Is(c.Err, ErrMTCloudKey) || srv.releases == mt || asrSrv.releases == asr {
		t.Errorf("key gone from the keychain: running %v, err %v, translation's server freed %d times, recognition's %d", c.Running, c.Err, srv.releases-mt, asrSrv.releases-asr)
	}
}

func TestSceneEngineErrorStaysWithItsScene(t *testing.T) {
	c, f, _ := sceneEngineCore(t)
	mine := c.SaveEndpoint(prefs.Endpoint{Name: "Mine", URL: "http://127.0.0.1:9/v1", Model: "m"}, "")
	broken, fine := c.AddScene("FF7"), c.AddScene("VTuber")
	c.UpdateScene(broken, func(sc *scene.Scene) { sc.MT = prefs.EndpointEngine("gone") })
	c.UpdateScene(fine, func(sc *scene.Scene) { sc.MT = prefs.EndpointEngine(mine) })
	c.SetScene(broken)
	c.Start()
	if !errors.Is(c.Err, ErrNoEndpoint) {
		t.Fatalf("err %v", c.Err)
	}
	c.SetScene(fine)
	if c.Err != nil {
		t.Errorf("another scene shows %v", c.Err)
	}
	c.DeleteEndpoint(mine)()
	if c.Running || len(f.sessions) != 0 {
		t.Error("undoing a deletion started translating")
	}
}

func TestSceneEngineShortOfMemory(t *testing.T) {
	c, f, m := sceneEngineCore(t)
	m.ready["local-2b"] = true
	id := c.AddScene("FF7")
	c.SetSceneEngine(id, MT, "local-2b")
	c.SetScene(id)
	c.Start()
	f.flush(t, 1)
	c.deps.GPU = func() (uint64, bool) { return 1 << 30, true }
	e, _ := c.Engine(MT, "local-2b")
	if c.Usable(e) || !c.Startable(e) {
		t.Fatalf("usable %v, startable %v", c.Usable(e), c.Startable(e))
	}
	c.Changed()
	if len(f.sessions) != 1 || !c.Running || c.runEngines.MT != "local-2b" {
		t.Errorf("a notice moved the session: %d sessions, running %v, ran %q", len(f.sessions), c.Running, c.runEngines.MT)
	}
	f.pause(t, c)
	c.Start()
	f.flush(t, 1)
	if !c.Running || c.Err != nil || c.runEngines.MT != "local-2b" {
		t.Errorf("started: running %v, err %v, ran %q", c.Running, c.Err, c.runEngines.MT)
	}
}

func TestSceneEndpointDeleted(t *testing.T) {
	c, f, _ := sceneEngineCore(t)
	ep := prefs.EndpointEngine(c.SaveEndpoint(prefs.Endpoint{Name: "Mine", URL: "http://127.0.0.1:9/v1", Model: "m"}, "sk-1"))
	id := c.AddScene("FF7")
	c.SetScene(id)
	c.SetSceneEngine(id, MT, ep)
	c.Start()
	f.flush(t, 1)
	eid, _ := prefs.EndpointOf(ep)
	undo := c.DeleteEndpoint(eid)
	if c.Running || !errors.Is(c.Err, ErrNoEndpoint) || c.SceneEngine(id, MT) != ep || len(f.sessions) != 1 {
		t.Fatalf("endpoint deleted: running %v, err %v, scene %q, %d sessions", c.Running, c.Err, c.SceneEngine(id, MT), len(f.sessions))
	}
	undo()
	f.flush(t, 1)
	if !c.Running || c.runEngines.MT != ep || len(f.sessions) != 2 {
		t.Errorf("undone: running %v, ran %q, %d sessions", c.Running, c.runEngines.MT, len(f.sessions))
	}
}

func TestUsableEngines(t *testing.T) {
	c, _, m := sceneEngineCore(t)
	m.ready["local-2b"] = true
	has := func(k Kind, id string) bool {
		return slices.ContainsFunc(c.UsableEngines(k), func(e Engine) bool { return e.ID == id })
	}
	if !has(MT, "local-2b") || has(MT, "local-9b") || !has(MT, "cloud") || has(MT, HyMTCloud) || has(ASR, QwenCloud) || has(ASR, "sensevoice-small") {
		t.Errorf("usable %v / %v", c.UsableEngines(MT), c.UsableEngines(ASR))
	}
	c.SaveAPI(prefs.Service{ID: QwenCloud}, "sk-1")
	if !has(ASR, QwenCloud) {
		t.Error("a cloud service with its key")
	}
}

func TestSceneRecognitionGoneKeepsLanguage(t *testing.T) {
	c, f, _ := sceneEngineCore(t)
	id := c.AddScene("VTuber")
	c.SetSceneEngine(id, ASR, "sensevoice-small")
	c.UpdateScene(id, func(sc *scene.Scene) { sc.ASR, sc.Src, sc.Tgt = "sensevoice-small", lang.Auto, "zh" })
	c.SavePrefs()
	if err := c.FlushSettings(); err != nil {
		t.Fatal(err)
	}
	c.Prefs.Scene, c.Prefs.Src, c.Prefs.Tgt = id, lang.Auto, "zh"
	c.loadScenes()
	c.Start()
	if !errors.Is(c.Err, ErrASRMissing) || c.Prefs.Src != lang.Auto || len(f.sessions) != 0 {
		t.Errorf("the scene's model is gone: err %v, hears %q, %d sessions", c.Err, c.Prefs.Src, len(f.sessions))
	}
}

func TestSceneModelDownloadedAgain(t *testing.T) {
	c, f, m := sceneEngineCore(t)
	a, b := c.AddScene("A"), c.AddScene("B")
	m.ready["local-2b"] = true
	c.SetSceneEngine(a, MT, "local-2b")
	c.SetSceneEngine(b, MT, "local-2b")
	delete(m.ready, "local-2b")
	c.SetScene(a)
	c.Start()
	if !errors.Is(c.Err, ErrModelMissing) || c.Running || c.serving() != "" {
		t.Fatalf("missing: running %v, err %v, serving %q", c.Running, c.Err, c.serving())
	}
	m.ready["local-2b"] = true
	c.SetScene(b)
	c.Start()
	f.flush(t, 1)
	if len(f.sessions) != 1 || c.runEngines.MT != "local-2b" || c.serving() != "local-2b" {
		t.Fatalf("started after downloading: %d sessions, ran %q, serving %q", len(f.sessions), c.runEngines.MT, c.serving())
	}
	delete(m.ready, "local-2b")
	c.Changed()
	m.ready["local-2b"] = true
	c.Changed()
	if len(f.sessions) != 1 || !c.Running || c.runEngines.MT != "local-2b" {
		t.Errorf("a notice moved the session: %d sessions, running %v, ran %q", len(f.sessions), c.Running, c.runEngines.MT)
	}
}

func TestRetranslatingKeepsLiveServer(t *testing.T) {
	c, f, m := sceneEngineCore(t)
	srv := c.deps.Server.(*fakeServer)
	m.ready["local-2b"], m.ready["local-9b"] = true, true
	a, b, d := c.AddScene("A"), c.AddScene("B"), c.AddScene("D")
	c.SetSceneEngine(a, MT, "local-2b")
	c.SetSceneEngine(b, MT, prefs.EndpointEngine(c.SaveEndpoint(prefs.Endpoint{Name: "Mine", URL: "http://127.0.0.1:9/v1", Model: "m"}, "sk-1")))
	c.SetSceneEngine(d, MT, "local-9b")
	acquire := func(scene string) error {
		t.Helper()
		ready, err := c.retranslator(c.SceneActive(scene, MT))
		if err != nil {
			return err
		}
		done := make(chan error, 1)
		go func() { _, err := ready(context.Background()); done <- err }()
		return waitFor(t, f, done)
	}
	cloud, err := c.retranslator(c.SceneActive(b, MT))
	if err != nil {
		t.Fatal(err)
	}
	c.SetScene(a)
	c.Start()
	f.flush(t, 1)
	releases := srv.releases
	if _, err := cloud(context.Background()); err != nil || srv.releases != releases {
		t.Errorf("an API made before the subtitles started stopped their server: %v, %d releases", err, srv.releases-releases)
	}
	if err := acquire(b); err != nil || srv.releases != releases {
		t.Errorf("an API stopped the live server: %v, %d releases", err, srv.releases-releases)
	}
	if err := acquire(d); !errors.Is(err, ErrModelBusy) {
		t.Errorf("another on-device model while subtitles run: %v", err)
	}
	if err := acquire(a); err != nil {
		t.Errorf("the model the subtitles use: %v", err)
	}
	f.pause(t, c)
	c.Image = ImageView{PNG: []byte{1}, Via: "local-9b", Running: true}
	if err := acquire(a); !errors.Is(err, ErrModelBusy) {
		t.Errorf("another on-device model while a picture translates: %v", err)
	}
}

func TestSceneServiceKeyRemovedWhileOpen(t *testing.T) {
	c, f, _ := sceneEngineCore(t)
	sec := c.deps.Secrets.(fakeSecrets)
	c.SaveAPI(prefs.Service{ID: QwenCloud}, "sk-1")
	c.SaveAPI(prefs.Service{ID: HyMTCloud}, "sk-2")
	id := c.AddScene("Stream")
	c.SetSceneEngine(id, ASR, QwenCloud)
	c.SetSceneEngine(id, MT, HyMTCloud)
	c.SetScene(id)
	delete(sec, apiKey(QwenCloud))
	c.Start()
	f.flush(t, 1)
	if c.Running || !errors.Is(c.Err, ErrASRCloudKey) || len(f.sessions) != 0 {
		t.Errorf("started without the recognition key: running %v, err %v", c.Running, c.Err)
	}
	c.SaveAPI(prefs.Service{ID: QwenCloud}, "sk-1")
	delete(sec, apiKey(HyMTCloud))
	c.Start()
	f.flush(t, 1)
	if c.Running || !errors.Is(c.Err, ErrMTCloudKey) || len(f.sessions) != 0 {
		t.Errorf("started without the translation key: running %v, err %v", c.Running, c.Err)
	}
	c.SaveAPI(prefs.Service{ID: HyMTCloud}, "sk-2")
	c.Start()
	f.flush(t, 1)
	if !c.Running || c.runEngines.ASR != QwenCloud || c.runEngines.MT != HyMTCloud {
		t.Fatalf("keys saved again: running %v, err %v, ran %+v", c.Running, c.Err, c.runEngines)
	}
	clear(sec)
	c.EngineService.keysAt = c.EngineService.keysAt.Add(-RefreshEvery - time.Second)
	if slices.ContainsFunc(c.UsableEngines(ASR), func(e Engine) bool { return e.ID == QwenCloud }) {
		t.Error("the picker still offers a service whose key was removed")
	}
}

func TestDeletingDefaultKeepsSceneServer(t *testing.T) {
	c, f, m := sceneEngineCore(t)
	srv := c.deps.Server.(*fakeServer)
	m.ready["local-2b"], m.ready["local-9b"] = true, true
	c.SetEngine("local-2b")
	id := c.AddScene("FF7")
	c.SetSceneEngine(id, MT, "local-9b")
	c.SetScene(id)
	c.Start()
	f.flush(t, 1)
	stops := srv.stops
	c.DeleteModel("local-2b")
	if srv.stops != stops || len(f.sessions) != 1 || !c.Running || c.Prefs.MT != "cloud" {
		t.Errorf("stopped %d times, %d sessions, running %v, default %q", srv.stops-stops, len(f.sessions), c.Running, c.Prefs.MT)
	}
	c.DeleteModel("local-9b")
	if srv.stops == stops || c.Running || !errors.Is(c.Err, ErrModelMissing) {
		t.Errorf("the scene's own deleted: %d stops, running %v, err %v", srv.stops-stops, c.Running, c.Err)
	}
}

type gatedServer struct {
	*fakeServer
	gated string
	gate  chan struct{}
}

func (s *gatedServer) Ensure(ctx context.Context, path string) (string, error) {
	if path == s.gated {
		<-s.gate
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return s.fakeServer.Ensure(ctx, path)
}

func waitFor(t *testing.T, f *fake, done <-chan error) error {
	t.Helper()
	var err error
	f.until(t, func() bool {
		select {
		case err = <-done:
			return true
		default:
			return false
		}
	})
	return err
}

func (s *gatedServer) EnsureProjector(ctx context.Context, path string) (string, error) {
	return s.Ensure(ctx, path)
}

func TestLiveStartedWhileRetranslatingWaits(t *testing.T) {
	c, f, m := sceneEngineCore(t)
	g := &gatedServer{fakeServer: &fakeServer{}, gated: m.Path("local-2b"), gate: make(chan struct{})}
	c.deps.Server = g
	c.EngineService = newEngineService(c.work, m, g, nil, c.deps.Secrets, c.changed)
	m.ready["local-2b"], m.ready["local-9b"] = true, true
	a, b := c.AddScene("A"), c.AddScene("B")
	c.SetSceneEngine(a, MT, "local-2b")
	c.SetSceneEngine(b, MT, "local-9b")
	ready, err := c.retranslator(c.SceneActive(a, MT))
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, err := ready(context.Background()); done <- err }()
	f.flush(t, 1)
	c.SetScene(b)
	c.Start()
	f.flush(t, 1)
	close(g.gate)
	if err := waitFor(t, f, done); !errors.Is(err, ErrModelBusy) {
		t.Errorf("retranslating took the server from live subtitles: %v", err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if !slices.Equal(g.ensured, []string{m.Path("local-9b")}) || !c.Running || c.serving() != "local-9b" {
		t.Errorf("loaded %q, running %v, serving %q", g.ensured, c.Running, c.serving())
	}
}

func TestCanceledRetranslationLeavesRetryClaim(t *testing.T) {
	c, f, m := sceneEngineCore(t)
	g := &gatedServer{fakeServer: &fakeServer{}, gated: m.Path("local-2b"), gate: make(chan struct{})}
	c.deps.Server = g
	c.EngineService = newEngineService(c.work, m, g, nil, c.deps.Secrets, c.changed)
	m.ready["local-2b"], m.ready["local-9b"] = true, true
	a, b := c.AddScene("A"), c.AddScene("B")
	c.SetSceneEngine(a, MT, "local-2b")
	c.SetSceneEngine(b, MT, "local-9b")
	acquire := func(ctx context.Context) <-chan error {
		ready, err := c.retranslator(c.SceneActive(a, MT))
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { _, err := ready(ctx); done <- err }()
		return done
	}
	posted := func(n int) []func() {
		t.Helper()
		for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
			f.mu.Lock()
			if len(f.posted) >= n {
				fns := f.posted
				f.posted = nil
				f.mu.Unlock()
				return fns
			}
			f.mu.Unlock()
		}
		t.Fatalf("fewer than %d posted", n)
		return nil
	}
	old, cancel := context.WithCancel(context.Background())
	first := acquire(old)
	stale := posted(1)[0]
	cancel()
	if err := <-first; !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled: %v", err)
	}
	for _, fn := range posted(1) {
		fn()
	}
	retry := acquire(context.Background())
	posted(1)[0]()
	stale()
	late := make(chan error, 1)
	c.SetScene(b)
	c.Start()
	f.flush(t, 1)
	close(g.gate)
	go func() { late <- <-retry }()
	if err := waitFor(t, f, late); !errors.Is(err, ErrModelBusy) {
		t.Errorf("the retry kept the server from live subtitles: %v", err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if !slices.Equal(g.ensured, []string{m.Path("local-9b")}) || c.serving() != "local-9b" {
		t.Errorf("loaded %q, serving %q", g.ensured, c.serving())
	}
}

func TestRetranslateWithSourceScene(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		own, targetOwn, gone bool
		wantOwn, wantDefault int32
	}{
		{"its own, into a new scene", true, false, false, 1, 0},
		{"the default, into a scene with its own", false, true, false, 0, 1},
		{"deleted, into a scene with its own", false, true, true, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, f, _ := sceneEngineCore(t)
			c.deps.HistoryDir = t.TempDir()
			server := func(got *atomic.Int32) string {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					got.Add(1)
					io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: [DONE]\n\n")
				}))
				t.Cleanup(srv.Close)
				return prefs.EndpointEngine(c.SaveEndpoint(prefs.Endpoint{Name: "API", URL: srv.URL, Model: "m"}, ""))
			}
			var own, byDefault atomic.Int32
			ownID := server(&own)
			c.SetEngine(server(&byDefault))
			from, to := c.AddScene("Calls"), c.AddScene("FF7")
			if tc.own {
				c.SetSceneEngine(from, MT, ownID)
			}
			if tc.targetOwn {
				c.SetSceneEngine(to, MT, ownID)
			}
			c.AddTerm(to, scene.Term{Src: said, Tgt: "Cloud"})
			path := keepSession(t, c.deps.HistoryDir, from, time.Now(), said)
			if tc.gone {
				c.DeleteScene(from)
			}
			c.Retranslate([]string{path}, from, to)
			f.until(t, func() bool { return c.Retranslating.Finished })
			if r := c.Retranslating; r.Err != nil || r.Done != 1 {
				t.Errorf("retranslating %+v", r)
			}
			if own.Load() != tc.wantOwn || byDefault.Load() != tc.wantDefault {
				t.Errorf("sent to the scene's own %d times, to the default %d times", own.Load(), byDefault.Load())
			}
		})
	}
}
