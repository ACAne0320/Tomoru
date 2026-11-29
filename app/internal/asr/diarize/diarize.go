package diarize

import (
	"encoding/base64"
	"errors"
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
	turns  chan turn
	ready  chan struct{}
	failed chan error
	once   bool
}

func Start(bin, lib, model string, gpu int) (*Client, error) {
	c := &Client{turns: make(chan turn, 16), ready: make(chan struct{}), failed: make(chan error, 1)}
	p, err := engine.Diarize(bin, lib, model, gpu, c.event)
	if err != nil {
		return nil, err
	}
	c.p = p
	select {
	case <-c.ready:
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

func (c *Client) Push(pcm []byte) error {
	return c.p.Diarize(base64.StdEncoding.EncodeToString(pcm))
}

func (c *Client) Stop() { c.p.Stop() }

type Tracker struct {
	client  *Client
	turns   chan turn
	base    int64
	started bool
	last    int
	pending []turn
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
			t.client.Stop()
		}
	}
}

func (t *Tracker) Poll() (cut int64, speaker int, switched bool) {
	for {
		select {
		case e := <-t.turns:
			if e.speaker == t.last {
				continue
			}
			t.last = e.speaker
			t.pending = append(t.pending, e)
		default:
			if len(t.pending) == 0 {
				return 0, 0, false
			}
			e := t.pending[0]
			t.pending = t.pending[1:]
			return t.base + int64(e.at*Rate), e.speaker, true
		}
	}
}

func (t *Tracker) Stop() {
	if t.client != nil {
		t.client.Stop()
	}
}
