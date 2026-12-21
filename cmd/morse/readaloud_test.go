package main

import (
	"errors"
	"slices"
	"testing"

	"github.com/morse-im/morse/internal/speech"
)

type fakePrism struct {
	calls []string

	screenReader bool
	canPause     bool
	canResume    bool
	canRate      bool
	canVolume    bool
	canVoice     bool
	rate         float32
	volume       float32
	voice        int
	voices       []speech.Voice
}

func (p *fakePrism) Speak(text string, interrupt bool) error {
	if !interrupt {
		return errors.New("expected interruption")
	}
	p.calls = append(p.calls, text)
	return nil
}

func (p *fakePrism) Stop() error {
	p.calls = append(p.calls, "stop")
	return nil
}

func (p *fakePrism) Pause() error {
	p.calls = append(p.calls, "pause")
	return nil
}

func (p *fakePrism) Resume() error {
	p.calls = append(p.calls, "resume")
	return nil
}

func (p *fakePrism) SetRate(rate float32) error {
	p.rate = rate
	return nil
}

func (p *fakePrism) Rate() (float32, error) {
	return p.rate, nil
}

func (p *fakePrism) SetVolume(volume float32) error {
	p.volume = volume
	return nil
}

func (p *fakePrism) Volume() (float32, error) {
	return p.volume, nil
}

func (p *fakePrism) SetVoice(id int) error {
	p.voice = id
	return nil
}

func (p *fakePrism) Voice() (int, error) {
	return p.voice, nil
}

func (p *fakePrism) Voices() ([]speech.Voice, error) {
	return p.voices, nil
}

func (p *fakePrism) CanPause() bool {
	return p.canPause
}

func (p *fakePrism) CanResume() bool {
	return p.canResume
}

func (p *fakePrism) CanSetRate() bool {
	return p.canRate
}

func (p *fakePrism) CanSetVolume() bool {
	return p.canVolume
}

func (p *fakePrism) CanSetVoice() bool {
	return p.canVoice
}

func (p *fakePrism) IsScreenReader() bool {
	return p.screenReader
}

func (p *fakePrism) Close() error {
	p.calls = append(p.calls, "close")
	return nil
}

func TestReadAloudLifecycle(t *testing.T) {
	p := new(fakePrism)
	reader := &readAloud{open: func() (prismReader, error) {
		p.calls = append(p.calls, "open")
		return p, nil
	}}
	for _, err := range []error{reader.Stop(), reader.Read("first"), reader.Read("second"), reader.Stop(), reader.Close(), reader.Close()} {
		if err != nil {
			t.Fatal(err)
		}
	}
	if reader.Read("late") == nil || !slices.Equal(p.calls, []string{"open", "first", "second", "stop", "close"}) {
		t.Fatalf("calls: %v", p.calls)
	}
}

func TestReadAloudOpenFailure(t *testing.T) {
	failure := errors.New("unavailable")
	reader := &readAloud{open: func() (prismReader, error) { return nil, failure }}
	if !errors.Is(reader.Read("message"), failure) || reader.Close() != nil {
		t.Fatal("unexpected open or close result")
	}
}

func TestReadAloudControls(t *testing.T) {
	p := &fakePrism{
		canPause: true, canResume: true, canRate: true, canVolume: true, canVoice: true,
		rate: 1.25, volume: 0.5, voice: 7, voices: []speech.Voice{{ID: 7, Name: "Voice", Language: "en"}},
	}
	reader := &readAloud{open: func() (prismReader, error) { return p, nil }}
	controls, err := reader.Controls()
	if err != nil || !controls.CanPause || !controls.CanResume || !controls.CanRate || !controls.CanVolume ||
		!controls.CanVoice || controls.Voice != 7 || controls.Rate != 1.25 || controls.Volume != 0.5 || len(controls.Voices) != 1 {
		t.Fatalf("controls = %+v, err = %v", controls, err)
	}
	results := []error{reader.Pause(), reader.Resume(), reader.SetRate(1.5), reader.SetVolume(0.25), reader.SetVoice(3)}
	if slices.ContainsFunc(results, func(err error) bool { return err != nil }) {
		t.Fatalf("control errors: %v", results)
	}
	if p.rate != 1.5 || p.volume != 0.25 || p.voice != 3 || !slices.Equal(p.calls, []string{"pause", "resume"}) {
		t.Fatalf("fake state: %+v", p)
	}
}

func TestReadAloudControlsUnsupported(t *testing.T) {
	p := new(fakePrism)
	reader := &readAloud{open: func() (prismReader, error) { return p, nil }}
	controls, err := reader.Controls()
	if err != nil || controls.CanPause || controls.CanResume || controls.CanRate || controls.CanVolume || controls.CanVoice || len(controls.Voices) != 0 {
		t.Fatalf("controls = %+v, err = %v", controls, err)
	}
}
