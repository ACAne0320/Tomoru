package llama

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"tomoru/internal/asr/batch"
)

func TestUnlooped(t *testing.T) {
	for in, want := range map[string]string{
		"아, 막, 막, 막, 막, 막, 막, 막, 막, 막, 막,":        "아, 막",
		"そうそうそうそうそうそうそうそうそうそうそう":                  "そう",
		"Hello. " + strings.Repeat("the end ", 5): "Hello. the end",
		strings.Repeat("あ", 20) + "って":            "あ",
	} {
		if got, looped := unlooped(in); !looped || got != want {
			t.Errorf("unlooped(%q) = %q, %v; want %q", in, got, looped, want)
		}
	}
	for _, in := range []string{
		"ははははは、そうだね。",
		"ha ha ha ha. Very funny.",
		strings.Repeat("あ", 19),
		"no no no no no",
		"これは普通の文です。",
		"",
	} {
		if got, looped := unlooped(in); looped || got != in {
			t.Errorf("unlooped(%q) = %q, %v; want it kept", in, got, looped)
		}
	}
}

func TestCohereText(t *testing.T) {
	if got := cohereText(" 《鬼灭之刃》第二季。 "); got != "鬼灭之刃第二季。" {
		t.Errorf("cohereText = %q", got)
	}
}

func cohereServer(t *testing.T, tasks *[]string, deltas func(n int) ([]string, string)) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got struct {
			Messages []struct {
				Role    string
				Content json.RawMessage
			}
			Stream    bool
			MaxTokens int `json:"max_tokens"`
		}
		json.NewDecoder(r.Body).Decode(&got)
		if !got.Stream || len(got.Messages) != 2 || got.Messages[0].Role != "system" || got.MaxTokens < tokensMore {
			t.Errorf("request %+v", got)
		}
		var task string
		json.Unmarshal(got.Messages[0].Content, &task)
		*tasks = append(*tasks, task)
		w.Header().Set("Content-Type", "text/event-stream")
		ds, finish := deltas(len(*tasks))
		for _, d := range ds {
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n", d)
			w.(http.Flusher).Flush()
		}
		if finish == "" {
			select {
			case <-r.Context().Done():
			case <-time.After(time.Second):
				t.Error("a looping decode was not cut off")
			}
			return
		}
		fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":%q}]}\n\ndata: [DONE]\n\n", finish)
	}))
}

func TestCohere(t *testing.T) {
	var tasks []string
	srv := cohereServer(t, &tasks, func(n int) ([]string, string) {
		switch n {
		case 1:
			return []string{"《", "鬼滅", "》", "だ", "。"}, "stop"
		case 2:
			return []string{"막, ", "막, ", "막, ", "막, ", "막, ", "막, ", "막, ", "막, "}, ""
		}
		return []string{"끝", "끝"}, "length"
	})
	defer srv.Close()
	d := NewCohere(srv.URL, "ja")
	defer d.Stop()
	var partials []string
	ps, err := d.DecodeStream(context.Background(), make([]byte, 3200), func(p []batch.Piece) {
		var b strings.Builder
		for _, x := range p {
			b.WriteString(x.Text)
		}
		partials = append(partials, b.String())
	})
	if err != nil || len(ps) == 0 || ps[0].Lang != "ja" {
		t.Fatalf("pieces %+v: %v", ps, err)
	}
	if !slices.Equal(partials, []string{"鬼滅", "鬼滅だ", "鬼滅だ。"}) {
		t.Errorf("partials %q", partials)
	}
	for _, want := range []string{"막,", ""} {
		ps, err := d.Decode(context.Background(), make([]byte, 3200))
		var got strings.Builder
		for _, p := range ps {
			got.WriteString(p.Text)
		}
		if err != nil || got.String() != want {
			t.Errorf("want %q, got %+v: %v", want, ps, err)
		}
	}
	auto := NewCohere(srv.URL, "auto")
	defer auto.Stop()
	if ps, err := auto.Decode(context.Background(), make([]byte, 3200)); err != nil || len(ps) != 0 {
		t.Errorf("auto: %+v: %v", ps, err)
	}
	if !slices.Equal(tasks, []string{"<|verbatim|><|ja|>", "<|verbatim|><|ja|>", "<|verbatim|><|ja|>", "<|verbatim|><|unklang|>"}) {
		t.Errorf("tasks %q", tasks)
	}
	if yue := NewCohere(srv.URL, "yue"); yue.task != "<|verbatim|><|unklang|>" || yue.code != "" {
		t.Errorf("a language Cohere doesn't know: %+v", yue)
	}
}
