package main

import (
	"errors"
	"slices"
	"testing"
)

type fakePrism struct{ calls []string }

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
