package diarize

import (
	"encoding/base64"
	"errors"
	"log"
	"sync"
	"time"

	"tomoru/internal/engine"
)

const Rate = 16000

type turn struct {
	at      float64
	speaker int
}

type Client struct {
	p      *engine.Process
	audio  chan string
	turns  chan turn
	ready  chan struct{}
	failed chan error
	once   bool
}

func Start(bin, lib, model string, gpu int) (*Client, error) {
	c := &Client{audio: make(chan string, behind), turns: make(chan turn, 16), ready: make(chan struct{}), failed: make(chan error, 1)}
	p, err := engine.Diarize(bin, lib, model, gpu, c.event)
	if err != nil {
		return nil, err
	}
	c.p = p
	select {
	case <-c.ready:
		go c.write()
		return c, nil
	case err := <-c.failed:
		p.Stop()
		return nil, err
	case <-p.Done():
		return nil, errors.New("diarize: tomoru-asr ended")
	case <-time.After(90 * time.Second):
		p.Stop()
		return nil, errors.New("diarize: the runtime did not start")
	}
}

func (c *Client) event(ev engine.Event) {
	switch ev.Type {
	case engine.EventReady:
		if !c.once {
			c.once = true
			close(c.ready)
		}
	case engine.EventSpeaker:
		select {
		case c.turns <- turn{at: ev.T, speaker: ev.Speaker}:
		default:
		}
	case engine.EventError:
		select {
		case c.failed <- errors.New("diarize: " + ev.Code + ": " + ev.Message):
		default:
		}
	}
}

const behind = 300

var errBehind = errors.New("diarize: fell 30 s behind the audio")

func (c *Client) Push(pcm []byte) error {
	select {
	case c.audio <- base64.StdEncoding.EncodeToString(pcm):
		return nil
	default:
		return errBehind
	}
}

func (c *Client) write() {
	for {
		select {
		case pcm := <-c.audio:
			if c.p.Diarize(pcm) != nil {
				return
			}
		case <-c.p.Done():
			return
		}
	}
}

func (c *Client) Stop() { c.p.Stop() }

type Tracker struct {
	client  *Client
	turns   chan turn
	base    int64
	started bool
	last    int
	numbers map[int]int
	pending []turn
	at      []int64
	who     []int
}

func Open(bin, lib, model string, gpu int) (*Tracker, error) {
	c, err := Start(bin, lib, model, gpu)
	if err != nil && gpu >= 0 {
		c, err = Start(bin, lib, model, -1)
	}
	if err != nil {
		return nil, err
	}
	return &Tracker{client: c, turns: c.turns}, nil
}

func (t *Tracker) Observe(pcm []byte, at int64) {
	if len(pcm) < 2 {
		return
	}
	if !t.started {
		t.base, t.started = at, true
	}
	if t.client != nil {
		if err := t.client.Push(pcm); err != nil {
			log.Printf("speakers: %v", err)
			t.client.Stop()
			t.client = nil
		}
	}
}

func (t *Tracker) Poll() (cut int64, speaker int, switched bool) {
	t.arrive()
	if len(t.pending) == 0 {
		return 0, 0, false
	}
	e := t.pending[0]
	return t.cut(e), e.speaker, true
}

func (t *Tracker) SpeakerAt(at int64) int {
	t.arrive()
	for len(t.pending) > 0 {
		t.cut(t.pending[0])
	}
	spk := 0
	for i, cut := range t.at {
		if cut > at {
			break
		}
		spk = t.who[i]
	}
	return spk
}

func (t *Tracker) arrive() {
	for {
		select {
		case e := <-t.turns:
			if e.speaker == t.last {
				continue
			}
			t.last = e.speaker
			e.speaker = t.number(e.speaker)
			t.pending = append(t.pending, e)
		default:
			return
		}
	}
}

func (t *Tracker) number(speaker int) int {
	if n, ok := t.numbers[speaker]; ok {
		return n
	}
	if t.numbers == nil {
		t.numbers = map[int]int{}
	}
	t.numbers[speaker] = len(t.numbers) + 1
	return t.numbers[speaker]
}

func (t *Tracker) cut(e turn) int64 {
	t.pending = t.pending[1:]
	cut := t.base + int64(e.at*Rate)
	t.at = append(t.at, cut)
	t.who = append(t.who, e.speaker)
	return cut
}

func (t *Tracker) Stop() {
	if t.client != nil {
		t.client.Stop()
	}
}

type buffered struct {
	at  int64
	pcm []byte
}

type Late struct {
	mu      sync.Mutex
	t       *Tracker
	que     []buffered
	stopped bool
}

func StartLate(start func() (*Tracker, error)) *Late {
	l := &Late{}
	go func() {
		t, err := start()
		if err != nil {
			log.Printf("speakers: %v", err)
			return
		}
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.stopped {
			go t.Stop()
			return
		}
		for _, b := range l.que {
			t.Observe(b.pcm, b.at)
		}
		l.que = nil
		l.t = t
	}()
	return l
}

func (l *Late) Observe(pcm []byte, at int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.stopped {
		return
	}
	if l.t != nil {
		l.t.Observe(pcm, at)
		return
	}
	if len(l.que) < 1500 {
		l.que = append(l.que, buffered{at: at, pcm: append([]byte(nil), pcm...)})
	}
}

func (l *Late) Poll() (int64, int, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.t == nil {
		return 0, 0, false
	}
	return l.t.Poll()
}

func (l *Late) SpeakerAt(at int64) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.t == nil {
		return 0
	}
	return l.t.SpeakerAt(at)
}

func (l *Late) Stop() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.stopped = true
	l.que = nil
	if l.t != nil {
		t := l.t
		l.t = nil
		go t.Stop()
	}
}
