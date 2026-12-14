package llama

import (
	"bufio"
	"bytes"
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

	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

	"tomoru/internal/asr/batch"
	"tomoru/internal/lang"
	"tomoru/internal/models"
)

var Caps = batch.Caps{Volatile: .35, Gap: 1, Longest: 15, Untimed: true}

const rate = 16000

const ContextLimit = 300

const (
	tokensPerSecond = 12
	tokensMore      = 16
)

const sure = -15

const topLogprobs = 10

type Decoder struct {
	url     string
	current spoken
	auto    bool
	context string
	client  *http.Client
	done    chan struct{}
	stop    sync.Once
}

type spoken struct {
	name, code, grammar string
}

func New(url, code, context string) *Decoder {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.IdleConnTimeout = 3 * time.Second
	d := &Decoder{url: url, context: context, client: &http.Client{Transport: tr}, done: make(chan struct{}), auto: code == lang.Auto}
	if !d.auto {
		d.follow(code)
	}
	return d
}

func (d *Decoder) follow(code string) {
	if g := grammar(code); g != "" && code != lang.Auto {
		d.current = spoken{name(code), code, g}
	}
}

var autoGrammar = sync.OnceValue(func() string { return grammar(lang.Auto) })

func name(code string) string { return display.English.Tags().Name(language.Make(code)) }

var codes = sync.OnceValue(func() map[string]string {
	m := map[string]string{}
	for _, c := range models.Qwen3ASRLangs {
		m[name(c)] = c
	}
	return m
})

func grammar(code string) string {
	var names []string
	switch {
	case code == lang.Auto:
		for _, c := range models.Qwen3ASRLangs {
			names = append(names, `"`+name(c)+`"`)
		}
	case slices.Contains(models.Qwen3ASRLangs, code):
		names = []string{`"` + name(code) + `"`}
	default:
		return ""
	}
	return `root ::= "language " (` + strings.Join(append(names, `"None"`), " | ") + `) [^\x00]*`
}

func (d *Decoder) Decode(ctx context.Context, pcm []byte) ([]batch.Piece, error) {
	return d.DecodeStream(ctx, pcm, nil)
}

func (d *Decoder) DecodeStream(ctx context.Context, pcm []byte, onPartial func([]batch.Piece)) ([]batch.Piece, error) {
	text, heard, err := d.transcribe(ctx, pcm, onPartial)
	if err != nil {
		return nil, err
	}
	return toPieces(text, heard), nil
}

func toPieces(text, heard string) []batch.Piece {
	if !lang.Fits(text, heard) {
		heard = ""
	}
	pieces := batch.Pieces(text)
	for i := range pieces {
		pieces[i].Lang = heard
	}
	return pieces
}

func (d *Decoder) transcribe(ctx context.Context, pcm []byte, onPartial func([]batch.Piece)) (string, string, error) {
	if d.current.code == "" {
		any := ""
		if d.auto {
			any = autoGrammar()
		}
		a, err := d.ask(ctx, pcm, any, onPartial)
		heard := codes()[a.label]
		if d.auto {
			d.follow(heard)
		}
		return a.text, heard, err
	}
	a, err := d.ask(ctx, pcm, "", onPartial)
	heard := codes()[a.label]
	switch {
	case err != nil || a.label == d.current.name || a.label == "None":
		return a.text, d.current.code, err
	case heard != "" && d.auto && len(pcm) >= 2*rate*brief:
		d.follow(heard)
		return a.text, heard, nil
	case a.sessionLogprobAtMost < sure:
		if d.auto {
			d.follow(heard)
		}
		return a.text, heard, nil
	}
	a, err = d.ask(ctx, pcm, d.current.grammar, onPartial)
	return a.text, d.current.code, err
}

const brief = 1.5

type reply struct {
	text, label          string
	sessionLogprobAtMost float64
}

func (d *Decoder) ask(ctx context.Context, pcm []byte, grammar string, onPartial func([]batch.Piece)) (reply, error) {
	audio := map[string]any{"type": "input_audio", "input_audio": map[string]string{
		"data": base64.StdEncoding.EncodeToString(batch.WAV(pcm)), "format": "wav"}}
	messages := []map[string]any{{"role": "system", "content": d.context}, {"role": "user", "content": []any{audio}}}
	limit := tokensMore + tokensPerSecond*len(pcm)/(2*rate)
	request := map[string]any{"messages": messages, "temperature": 0, "max_tokens": limit, "cache_prompt": false, "reasoning_format": "none"}
	if onPartial != nil {
		request["stream"] = true
	}
	if grammar != "" {
		request["grammar"] = grammar
	} else if d.current.code != "" {
		request["logprobs"], request["top_logprobs"] = true, topLogprobs
	}
	body, err := json.Marshal(request)
	if err != nil {
		return reply{}, err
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
	r, err := d.post(ctx, body)
	if err != nil {
		return reply{}, fmt.Errorf("llama: %w", err)
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		b, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
		if err != nil {
			return reply{}, fmt.Errorf("llama: %w", err)
		}
		return reply{}, fmt.Errorf("llama: HTTP %d: %.200s", r.StatusCode, b)
	}
	if onPartial != nil {
		return d.readStream(r.Body, cancel, len(pcm), grammar, onPartial)
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		return reply{}, fmt.Errorf("llama: %w", err)
	}
	var out struct {
		Choices []struct {
			Message      struct{ Content string }
			FinishReason string `json:"finish_reason"`
			Logprobs     struct{ Content []step }
		}
	}
	if err := json.Unmarshal(b, &out); err != nil || len(out.Choices) == 0 {
		return reply{}, fmt.Errorf("llama: an answer without text: %.200s", b)
	}
	c := out.Choices[0]
	head, _, _ := strings.Cut(c.Message.Content, "<asr_text>")
	a := reply{label: strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(head), "language")), sessionLogprobAtMost: d.sessionLogprobAtMost(c.Logprobs.Content)}
	if c.FinishReason != "length" {
		a.text = answer(c.Message.Content)
	}
	return a, nil
}

func (d *Decoder) readStream(r io.Reader, cancel context.CancelFunc, pcmBytes int, grammar string, onPartial func([]batch.Piece)) (reply, error) {
	var content strings.Builder
	var steps []step
	var finishReason string
	var label, streamLang, lastSent string
	decided, emit, sawDone := false, false, false
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	for sc.Scan() {
		if sawDone {
			continue
		}
		data, ok := strings.CutPrefix(sc.Text(), "data: ")
		if !ok {
			continue
		}
		if data == "[DONE]" {
			sawDone = true
			continue
		}
		var chunk struct {
			Error *struct {
				Message string
			}
			Choices []struct {
				Delta        struct{ Content string }
				FinishReason string `json:"finish_reason"`
				Logprobs     struct{ Content []step }
			}
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return reply{}, fmt.Errorf("llama: bad stream chunk: %.200s", data)
		}
		if chunk.Error != nil {
			if msg := strings.TrimSpace(chunk.Error.Message); msg != "" {
				return reply{}, fmt.Errorf("llama: %s", msg)
			}
			return reply{}, fmt.Errorf("llama: stream error: %.200s", data)
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		c := chunk.Choices[0]
		if c.FinishReason != "" {
			finishReason = c.FinishReason
		}
		if len(c.Logprobs.Content) > 0 {
			steps = append(steps, c.Logprobs.Content...)
		}
		if c.Delta.Content == "" {
			continue
		}
		content.WriteString(c.Delta.Content)
		head, text, found := strings.Cut(content.String(), "<asr_text>")
		if !found {
			continue
		}
		if !decided {
			decided = true
			label = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(head), "language"))
			heard := codes()[label]
			lp := d.sessionLogprobAtMost(steps)
			switch {
			case label == "None":
			case d.current.code == "":
				streamLang, emit = heard, true
			case grammar != "" || label == d.current.name:
				streamLang, emit = d.current.code, true
			case heard != "" && d.auto && pcmBytes >= 2*rate*brief:
				streamLang, emit = heard, true
			case lp < sure:
				streamLang, emit = heard, true
			default:
				cancel()
				return reply{label: label, sessionLogprobAtMost: lp}, nil
			}
		}
		if emit {
			if trimmed := strings.TrimSpace(text); trimmed != "" && trimmed != lastSent {
				lastSent = trimmed
				onPartial(toPieces(trimmed, streamLang))
			}
		}
	}
	if err := sc.Err(); err != nil {
		return reply{}, fmt.Errorf("llama: %w", err)
	}
	if !sawDone && finishReason == "" {
		return reply{}, errors.New("llama: incomplete stream")
	}
	full := content.String()
	head, _, _ := strings.Cut(full, "<asr_text>")
	a := reply{label: strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(head), "language")), sessionLogprobAtMost: d.sessionLogprobAtMost(steps)}
	if finishReason != "length" {
		a.text = answer(full)
	}
	return a, nil
}

type step struct {
	Token       string
	TopLogprobs []struct {
		Token   string
		Logprob float64
	} `json:"top_logprobs"`
}

func (d *Decoder) sessionLogprobAtMost(steps []step) float64 {
	said := ""
	for _, s := range steps {
		if strings.TrimSpace(said) != "language" || strings.TrimSpace(s.Token) == "" {
			said += s.Token
			continue
		}
		least := 0.0
		for i, t := range s.TopLogprobs {
			if word := strings.TrimSpace(t.Token); len(word) >= 3 && strings.HasPrefix(d.current.name, word) {
				return t.Logprob
			}
			if i == 0 || t.Logprob < least {
				least = t.Logprob
			}
		}
		return least
	}
	return 0
}

func answer(s string) string {
	head, text, found := strings.Cut(s, "<asr_text>")
	if !found || strings.TrimSpace(head) == "language None" {
		return ""
	}
	return strings.TrimSpace(text)
}

func Warm(ctx context.Context, url string) error {
	d := New(url, "", "")
	defer d.Stop()
	_, _, err := d.transcribe(ctx, make([]byte, batch.BytesPerSecond), nil)
	return err
}

func (d *Decoder) post(ctx context.Context, body []byte) (*http.Response, error) {
	var r *http.Response
	var err error
	for attempt := range 2 {
		req, rerr := http.NewRequestWithContext(ctx, http.MethodPost, d.url+"/v1/chat/completions", bytes.NewReader(body))
		if rerr != nil {
			return nil, rerr
		}
		req.Header.Set("Content-Type", "application/json")
		r, err = d.client.Do(req)
		if err == nil || attempt == 1 || ctx.Err() != nil || !retryableIdle(err) {
			return r, err
		}
		d.client.CloseIdleConnections()
	}
	return r, err
}

func retryableIdle(err error) bool {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "server closed idle connection") ||
		strings.Contains(msg, "connection reset by peer") ||
		strings.Contains(msg, "broken pipe")
}

func (d *Decoder) Stop() {
	d.stop.Do(func() {
		close(d.done)
		d.client.CloseIdleConnections()
	})
}

func (d *Decoder) Done() <-chan struct{} { return d.done }

func (d *Decoder) Err() error { return nil }

var (
	_ batch.Decoder       = (*Decoder)(nil)
	_ batch.StreamDecoder = (*Decoder)(nil)
)
