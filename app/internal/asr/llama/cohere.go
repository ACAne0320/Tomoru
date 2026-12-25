package llama

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"tomoru/internal/asr/batch"
	"tomoru/internal/models"
)

type Cohere struct {
	url    string
	code   string
	task   string
	client *http.Client
	done   chan struct{}
	stop   sync.Once
}

func NewCohere(url, code string) *Cohere {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.IdleConnTimeout = 3 * time.Second
	d := &Cohere{url: url, task: "<|verbatim|><|unklang|>", client: &http.Client{Transport: tr}, done: make(chan struct{})}
	if slices.Contains(models.CohereLangs, code) {
		d.code, d.task = code, "<|verbatim|><|"+code+"|>"
	}
	return d
}

func (d *Cohere) Decode(ctx context.Context, pcm []byte) ([]batch.Piece, error) {
	return d.DecodeStream(ctx, pcm, nil)
}

func (d *Cohere) DecodeStream(ctx context.Context, pcm []byte, onPartial func([]batch.Piece)) ([]batch.Piece, error) {
	text, err := d.transcribe(ctx, pcm, onPartial)
	if err != nil {
		return nil, err
	}
	return toPieces(text, d.code), nil
}

func (d *Cohere) transcribe(ctx context.Context, pcm []byte, onPartial func([]batch.Piece)) (string, error) {
	audio := map[string]any{"type": "input_audio", "input_audio": map[string]string{
		"data": base64.StdEncoding.EncodeToString(batch.WAV(pcm)), "format": "wav"}}
	messages := []map[string]any{{"role": "system", "content": d.task}, {"role": "user", "content": []any{audio}}}
	limit := tokensMore + tokensPerSecond*len(pcm)/(2*rate)
	body, err := json.Marshal(map[string]any{"messages": messages, "temperature": 0, "max_tokens": limit, "cache_prompt": false, "stream": true})
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		select {
		case <-d.done:
			cancel()
		case <-ctx.Done():
		}
	}()
	r, err := post(ctx, d.client, d.url, body)
	if err != nil {
		return "", fmt.Errorf("llama: %w", err)
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		b, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
		if err != nil {
			return "", fmt.Errorf("llama: %w", err)
		}
		return "", fmt.Errorf("llama: HTTP %d: %.200s", r.StatusCode, b)
	}
	return d.read(r.Body, onPartial)
}

func (d *Cohere) read(r io.Reader, onPartial func([]batch.Piece)) (string, error) {
	var content strings.Builder
	var finishReason, lastSent string
	sawDone := false
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	for sc.Scan() {
		data, ok := strings.CutPrefix(sc.Text(), "data: ")
		if !ok {
			continue
		}
		if data == "[DONE]" {
			sawDone = true
			break
		}
		var chunk struct {
			Error *struct {
				Message string
			}
			Choices []struct {
				Delta        struct{ Content string }
				FinishReason string `json:"finish_reason"`
			}
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return "", fmt.Errorf("llama: bad stream chunk: %.200s", data)
		}
		if chunk.Error != nil {
			if msg := strings.TrimSpace(chunk.Error.Message); msg != "" {
				return "", fmt.Errorf("llama: %s", msg)
			}
			return "", fmt.Errorf("llama: stream error: %.200s", data)
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		c := chunk.Choices[0]
		if c.FinishReason != "" {
			finishReason = c.FinishReason
		}
		if c.Delta.Content == "" {
			continue
		}
		content.WriteString(c.Delta.Content)
		text, looped := unlooped(content.String())
		if looped {
			return cohereText(text), nil
		}
		if onPartial != nil {
			if t := cohereText(text); t != "" && t != lastSent {
				lastSent = t
				onPartial(toPieces(t, d.code))
			}
		}
	}
	if err := sc.Err(); err != nil {
		return "", fmt.Errorf("llama: %w", err)
	}
	if !sawDone && finishReason == "" {
		return "", errors.New("llama: incomplete stream")
	}
	if finishReason == "length" {
		return "", nil
	}
	return cohereText(content.String()), nil
}

func cohereText(s string) string {
	return strings.TrimSpace(strings.NewReplacer("《", "", "》", "").Replace(s))
}

const (
	loopUnit  = 16
	loopTimes = 5
	loopRunes = 20
)

func unlooped(s string) (string, bool) {
	rs := []rune(s)
	for i := range rs {
		for n := 1; n <= loopUnit && i+n*loopTimes <= len(rs); n++ {
			times := 1
			for j := i + n; j+n <= len(rs) && slices.Equal(rs[j:j+n], rs[i:i+n]); j += n {
				times++
			}
			if times >= loopTimes && times*n >= loopRunes {
				return string(rs[:i+n]), true
			}
		}
	}
	return s, false
}

func WarmCohere(ctx context.Context, url string) error {
	d := NewCohere(url, "")
	defer d.Stop()
	_, err := d.transcribe(ctx, make([]byte, batch.BytesPerSecond), nil)
	return err
}

func (d *Cohere) Stop() {
	d.stop.Do(func() {
		close(d.done)
		d.client.CloseIdleConnections()
	})
}

func (d *Cohere) Done() <-chan struct{} { return d.done }

func (d *Cohere) Err() error { return nil }

var (
	_ batch.Decoder       = (*Cohere)(nil)
	_ batch.StreamDecoder = (*Cohere)(nil)
)
