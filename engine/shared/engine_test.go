package shared

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestSharedProtocolFixtures(t *testing.T) {
	b, err := os.ReadFile("../../protocol/fixtures.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Events   []json.RawMessage
		Commands []json.RawMessage
	}
	if err := json.Unmarshal(b, &fixture); err != nil {
		t.Fatal(err)
	}
	produced := map[int]Event{
		2:  {Type: "state", State: "listening"},
		7:  {Type: "voice", On: false, T: 0},
		8:  {Type: "audio", T: 0, PCM: "AAD//wEA/38="},
		9:  {Type: "error", Code: "no-permission", Message: "off"},
		10: {Type: "access", State: "granted"},
		11: {Type: "app", ID: "example.app", Name: "Example"},
		12: {Type: "hello", Protocol: 1, Engine: "windows", Version: version},
		13: {Type: "area", X: -1920, Y: 40, Width: 300, Height: 120},
		17: {Type: "selection", Text: "チャプター7のボス戦", X: 1280, Y: 720},
		18: {Type: "dismiss", X: -1920, Y: 40},
		19: {Type: "access", State: "relogin"},
		20: {Type: "pointer", X: -1280, Y: 900},
	}
	for index, event := range produced {
		encoded, err := json.Marshal(event)
		if err != nil {
			t.Fatal(err)
		}
		var got, want any
		json.Unmarshal(encoded, &got)
		json.Unmarshal(fixture.Events[index], &want)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("event %d: got %s want %s", index, encoded, fixture.Events[index])
		}
	}
	var input []byte
	for _, c := range fixture.Commands {
		var line bytes.Buffer
		if err := json.Compact(&line, c); err != nil {
			t.Fatal(err)
		}
		input = append(append(input, line.Bytes()...), '\n')
	}
	var got []Command
	if err := readCommands(bytes.NewReader(input), func(c Command) { got = append(got, c) }); err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 || got[1].Type != "finalize" || got[2].Type != "future-command" || got[3].Type != "decode" || got[4].Type != "diarize" {
		t.Errorf("commands %+v", got)
	}
	if err := readCommands(strings.NewReader("{broken}\n"), func(Command) {}); err == nil {
		t.Error("malformed input accepted")
	}
}

type recordingSource struct{ name string }

func (s *recordingSource) Start(func([]int16)) error { return nil }

func micPlatform() Platform {
	return Platform{System: "Test", App: "<app>",
		Source:      func(app string) Source { return &recordingSource{"system " + app} },
		Mic:         func() Source { return &recordingSource{"microphone"} },
		HearsOneApp: true}
}

func sourceName(t *testing.T, s Source) string {
	t.Helper()
	r, ok := s.(*recordingSource)
	if !ok {
		t.Fatalf("source %T", s)
	}
	return r.name
}

func TestSelectSource(t *testing.T) {
	p := micPlatform()
	for _, c := range []struct {
		name, app string
		mic       bool
		want      string
	}{
		{"all system sound", "", false, "system "},
		{"one app", "com.apple.Safari", false, "system com.apple.Safari"},
		{"the microphone alone", "", true, "microphone"},
	} {
		src, err := selectSource(p, c.app, "", c.mic)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := sourceName(t, src); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	for _, c := range []struct {
		name, app, file string
		mic             bool
		code            string
	}{
		{"the microphone with an app", "com.apple.Safari", "", true, "capture-failed"},
		{"the microphone with a recording", "", "speech.wav", true, "capture-failed"},
	} {
		if _, err := selectSource(p, c.app, c.file, c.mic); err == nil || err.code != c.code {
			t.Errorf("%s: %+v, want %s", c.name, err, c.code)
		}
	}
	without := p
	without.Mic = nil
	if _, err := selectSource(without, "", "", true); err == nil || err.code != "no-microphone" {
		t.Errorf("a platform without a microphone: %+v", err)
	}
	if src, err := selectSource(without, "", "speech.wav", false); err != nil {
		t.Errorf("a recording: %v", err)
	} else if f, ok := src.(*FileSource); !ok || f.path != "speech.wav" {
		t.Errorf("a recording is %T, want the file", src)
	}
}

func TestHearer(t *testing.T) {
	var events []Event
	var voiced int
	h := NewHearer(func(e Event) { events = append(events, e) }, func(x []float32) { voiced += len(x) })
	now := time.Unix(0, 0)
	h.now = func() time.Time { return now }
	h.started = now

	h.Feed(make([]int16, chunk+100))
	if len(events) != 1 || events[0].Type != "audio" || events[0].T != 0 || voiced != chunk {
		t.Fatalf("one chunk: %+v, voiced %d", events, voiced)
	}
	if b, _ := base64.StdEncoding.DecodeString(events[0].PCM); len(b) != 2*chunk {
		t.Errorf("a chunk of %d bytes", len(b))
	}

	now = now.Add(200 * time.Millisecond)
	h.FillSilence()
	if len(events) != 1 {
		t.Fatalf("filled too soon: %d", len(events))
	}
	now = now.Add(time.Second)
	h.FillSilence()
	want := (12 * Rate / 10) / chunk
	if len(events) != want || events[want-1].T != float64((want-1)*chunk)/Rate {
		t.Fatalf("filled to %d chunks, the last at %v", len(events), events[len(events)-1].T)
	}
}

func TestHearerResumesWithoutSilenceBacklog(t *testing.T) {
	var events []Event
	h := NewHearer(func(e Event) { events = append(events, e) }, nil)
	now := time.Unix(0, 0)
	h.now = func() time.Time { return now }
	h.started = now
	h.Feed(make([]int16, chunk+100))

	now = now.Add(3 * time.Second)
	h.FillSilence()
	if h.sent > chunk+100+2*Rate {
		t.Fatalf("resumed with %d samples of silence", h.sent-chunk-100)
	}
	before := h.sent
	now = now.Add(time.Duration(chunk) * time.Second / Rate)
	h.FillSilence()
	if h.sent-before != chunk {
		t.Fatalf("the next tick still caught up: %d samples", h.sent-before)
	}
	for i, e := range events {
		if e.T != float64(i*chunk)/Rate {
			t.Fatalf("audio clock jumped at chunk %d: %v", i, e.T)
		}
	}
}

func wav(r, channels int, samples []int16) []byte {
	var b bytes.Buffer
	data := 2 * len(samples)
	b.WriteString("RIFF")
	binary.Write(&b, binary.LittleEndian, uint32(36+data))
	b.WriteString("WAVEfmt ")
	for _, v := range []any{uint32(16), uint16(1), uint16(channels), uint32(r), uint32(r * channels * 2), uint16(channels * 2), uint16(16)} {
		binary.Write(&b, binary.LittleEndian, v)
	}
	b.WriteString("data")
	binary.Write(&b, binary.LittleEndian, uint32(data))
	binary.Write(&b, binary.LittleEndian, samples)
	return b.Bytes()
}

func TestDecodeWAV(t *testing.T) {
	in := make([]int16, 2*4800)
	for i := range 4800 {
		in[2*i] = int16(16000 * math.Sin(2*math.Pi*400*float64(i)/48000))
	}
	got, err := decodeWAV(wav(48000, 2, in))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1600 {
		t.Fatalf("%d samples", len(got))
	}
	var peak int16
	for _, s := range got {
		peak = max(peak, s)
	}
	if peak < 7500 || peak > 8100 {
		t.Errorf("peak %d, want about 8000", peak)
	}
	same, err := decodeWAV(wav(16000, 1, []int16{1, -2, 3}))
	if err != nil || !reflect.DeepEqual(same, []int16{1, -2, 3}) {
		t.Errorf("16 kHz mono: %v, %v", same, err)
	}
	if _, err := decodeWAV([]byte("RIFF....WAVE")); err == nil {
		t.Error("no chunks accepted")
	}
	p := t.TempDir() + "/sample.wav"
	if err := os.WriteFile(p, wav(24000, 1, []int16{10, -20, 30}), 0o600); err != nil {
		t.Fatal(err)
	}
	pcm, rate, ch, err := ReadWAV(p)
	if err != nil || rate != 24000 || ch != 1 || !reflect.DeepEqual(pcm, []int16{10, -20, 30}) {
		t.Errorf("ReadWAV: pcm=%v rate=%d ch=%d err=%v", pcm, rate, ch, err)
	}
}

type script struct {
	speaking []bool
	i        int
}

func (s *script) Accept([]float32) { s.i++ }
func (s *script) Speaking() bool   { return s.i <= len(s.speaking) && s.speaking[s.i-1] }

func TestDetector(t *testing.T) {
	s := &script{speaking: []bool{false, false, false, false, true, true, true, true, true, true, true, false}}
	var got []string
	d := NewDetector(s, func(on bool, at float64) {
		b, _ := json.Marshal(Event{Type: "voice", On: on, T: at})
		got = append(got, string(b))
	})
	d.Feed(make([]float32, 12*window+100))
	want := []string{`{"type":"voice","on":true,"t":0.096}`, `{"type":"voice","on":false,"t":0.288}`}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
