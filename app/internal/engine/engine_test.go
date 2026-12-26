package engine

import (
	"errors"
	"strings"
	"testing"
)

func TestListenArgs(t *testing.T) {
	for _, c := range []struct {
		name string
		o    ListenOptions
		want []string
	}{
		{"all", ListenOptions{Locale: "ja-JP"}, []string{"listen", "--locale", "ja-JP"}},
		{"an app", ListenOptions{Locale: "ja-JP", App: "com.apple.Safari"}, []string{"listen", "--locale", "ja-JP", "--app", "com.apple.Safari"}},
		{"mic", ListenOptions{Locale: "ja-JP", Mic: true}, []string{"listen", "--locale", "ja-JP", "--mic"}},
		{"hear only", ListenOptions{Locale: "ja-JP", Mic: true, NoRecognition: true}, []string{"listen", "--locale", "ja-JP", "--mic", "--asr", "none"}},
	} {
		got := listenArgs(c.o)
		if strings.Join(got, " ") != strings.Join(c.want, " ") {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestRead(t *testing.T) {
	const hello = `{"type":"hello","protocol":1,"engine":"mac","version":"0.1.0"}` + "\n"
	var got []Event
	err := read(strings.NewReader(hello+
		`{"type":"state","state":"listening"}`+"\n"+
		`{"type":"result","final":true,"start":1.2,"end":1.5,"tokens":[{"text":"今日","start":1.2,"end":1.4,"conf":0.9},{"text":"は"}]}`+"\n"+
		`{"type":"clock","t":1.6}`+"\n"+
		`{"type":"later","field":1}`+"\n"), func(ev Event) { got = append(got, ev) })
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 || got[0].State != "listening" || got[2].T != 1.6 || got[3].Type != "later" {
		t.Fatalf("%+v", got)
	}
	r := got[1]
	if !r.Final || r.Start != 1.2 || r.End != 1.5 || r.Text() != "今日は" || *r.Tokens[0].Conf != 0.9 || r.Tokens[1].Start != nil {
		t.Errorf("%+v", r)
	}

	err = read(strings.NewReader(hello+`{"type":"error","code":"no-permission","message":"off"}`+"\n"+`{"type":"clock","t":1}`+"\n"), func(Event) { t.Error("an event after the error") })
	var e *Error
	if !errors.As(err, &e) || e.Code != "no-permission" {
		t.Errorf("error %v", err)
	}

	page := strings.Repeat("ボス戦", 200_000)
	var selected string
	if err := read(strings.NewReader(hello+`{"type":"selection","text":"`+page+`","x":1,"y":2}`+"\n"), func(ev Event) { selected = ev.Selected }); err != nil || selected != page {
		t.Errorf("a selection of %d bytes: %v, read %d", len(page), err, len(selected))
	}

	if err := read(strings.NewReader(`{"type":"hello","protocol":2}`+"\n"), func(Event) {}); err == nil {
		t.Error("protocol 2 was taken")
	}
}
