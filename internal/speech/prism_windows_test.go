//go:build windows

package speech

import (
	"errors"
	"os"
	"testing"
)

func TestPrismSpeaks(t *testing.T) {
	path := os.Getenv("MORSE_PRISM_LIB")
	if path == "" {
		t.Skip("set MORSE_PRISM_LIB to a Prism shared library to run the speech smoke test")
	}

	engine, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()

	t.Logf("Prism %s, backend %s, screen reader=%v, features=0x%x",
		engine.Version(), engine.BackendName(), engine.IsScreenReader(), engine.Features())
	voices, err := engine.Voices()
	switch {
	case errors.Is(err, ErrNotImplemented):
		t.Log("voice enumeration is not implemented by this backend")
	case err != nil:
		t.Fatal(err)
	default:
		t.Logf("voices: %v", voices)
	}
	err = engine.Speak("MORSE speech test.", true)
	if err != nil {
		t.Fatal(err)
	}
}
