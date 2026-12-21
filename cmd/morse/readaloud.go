package main

import (
	"io"
	"sync"

	"github.com/morse-im/morse/internal/speech"
	"github.com/morse-im/morse/internal/ui"
)

type prismSpeech interface {
	Speak(text string, interrupt bool) error
	Stop() error
	Pause() error
	Resume() error
	Close() error
}

type prismTuning interface {
	SetRate(rate float32) error
	Rate() (float32, error)
	SetVolume(volume float32) error
	Volume() (float32, error)
	SetVoice(id int) error
	Voice() (int, error)
	Voices() ([]speech.Voice, error)
}

type prismCapabilities interface {
	CanPause() bool
	CanResume() bool
	CanSetRate() bool
	CanSetVolume() bool
	CanSetVoice() bool
	IsScreenReader() bool
}

type prismReader interface {
	prismSpeech
	prismTuning
	prismCapabilities
}

var _ ui.SpeechController = (*readAloud)(nil)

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
	return r.withEngine(func(engine prismReader) error { return engine.Speak(text, true) })
}

func (r *readAloud) Stop() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.engine == nil {
		return nil
	}
	return r.engine.Stop()
}

func (r *readAloud) Pause() error {
	return r.withEngine(func(engine prismReader) error { return engine.Pause() })
}

func (r *readAloud) Resume() error {
	return r.withEngine(func(engine prismReader) error { return engine.Resume() })
}

func (r *readAloud) SetRate(rate float64) error {
	return r.withEngine(func(engine prismReader) error { return engine.SetRate(float32(rate)) })
}

func (r *readAloud) SetVolume(volume float64) error {
	return r.withEngine(func(engine prismReader) error { return engine.SetVolume(float32(volume)) })
}

func (r *readAloud) SetVoice(id int) error {
	return r.withEngine(func(engine prismReader) error { return engine.SetVoice(id) })
}

func (r *readAloud) Controls() (ui.SpeechControls, error) {
	var controls ui.SpeechControls
	err := r.withEngine(func(engine prismReader) error {
		controls = readSpeechControls(engine)
		return nil
	})
	return controls, err
}

func readSpeechControls(engine prismReader) ui.SpeechControls {
	controls := ui.SpeechControls{
		ScreenReader: engine.IsScreenReader(),
		CanPause:     engine.CanPause(),
		CanResume:    engine.CanResume(),
		CanRate:      engine.CanSetRate(),
		CanVolume:    engine.CanSetVolume(),
		CanVoice:     engine.CanSetVoice(),
	}
	if controls.CanRate {
		rate, err := engine.Rate()
		if err != nil {
			controls.CanRate = false
		} else {
			controls.Rate = float64(rate)
		}
	}
	if controls.CanVolume {
		volume, err := engine.Volume()
		if err != nil {
			controls.CanVolume = false
		} else {
			controls.Volume = float64(volume)
		}
	}
	if controls.CanVoice {
		controls.CanVoice = readSpeechVoices(engine, &controls)
	}
	return controls
}

func readSpeechVoices(engine prismReader, controls *ui.SpeechControls) bool {
	voices, err := engine.Voices()
	if err != nil || len(voices) == 0 {
		return false
	}
	for _, item := range voices {
		controls.Voices = append(controls.Voices, ui.SpeechVoice{ID: item.ID, Name: item.Name, Language: item.Language})
	}
	voice, err := engine.Voice()
	if err != nil {
		return false
	}
	controls.Voice = voice
	return true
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

func (r *readAloud) withEngine(fn func(prismReader) error) error {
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
	return fn(r.engine)
}
