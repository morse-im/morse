//go:build windows

package speech

import (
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

	t.Logf("Prism %s, backend %s", engine.Version(), engine.BackendName())
	if err := engine.Speak("MORSE speech test.", true); err != nil {
		t.Fatal(err)
	}
}
