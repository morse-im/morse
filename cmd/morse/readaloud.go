package main

import (
	"io"
	"sync"

	"github.com/morse-im/morse/internal/speech"
)

type prismReader interface {
	Speak(text string, interrupt bool) error
	Stop() error
	Close() error
}

// One lazy engine per server. Serialize requests with shutdown so a late
// request cannot reopen Prism after the server closes.
type readAloud struct {
	mu     sync.Mutex
	open   func() (prismReader, error)
	engine prismReader
}

func newReadAloud() *readAloud {
	return &readAloud{open: func() (prismReader, error) { return speech.OpenDefault() }}
}

func (r *readAloud) Read(text string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.open == nil {
		return io.ErrClosedPipe
	}
	if r.engine == nil {
		engine, err := r.open()
		if err != nil {
			return err
		}
		r.engine = engine
	}
	return r.engine.Speak(text, true)
}

func (r *readAloud) Stop() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.engine == nil {
		return nil
	}
	return r.engine.Stop()
}

func (r *readAloud) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.open = nil
	if r.engine == nil {
		return nil
	}
	engine := r.engine
	r.engine = nil
	return engine.Close()
}
