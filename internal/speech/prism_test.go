package speech

import (
	"errors"
	"testing"
)

func TestCStringCopiesUntilNUL(t *testing.T) {
	buffer := []byte("MORSE\x00trailing")
	if got := cString(&buffer[0]); got != "MORSE" {
		t.Fatalf("cString = %q, want %q", got, "MORSE")
	}
	if got := cString(nil); got != "" {
		t.Fatalf("cString(nil) = %q, want empty", got)
	}
}

func TestEngineCapabilityHelpers(t *testing.T) {
	all := featurePause | featureResume | featureSetRate | featureGetRate | featureSetVolume | featureGetVolume | featureSetVoice | featureGetVoice
	engine := &Engine{features: all}
	if !engine.CanPause() || !engine.CanResume() || !engine.CanSetRate() || !engine.CanSetVolume() || !engine.CanSetVoice() {
		t.Fatal("all advertised capabilities should be reported")
	}
	partial := &Engine{features: featureSetRate | featureGetVolume}
	if partial.CanPause() || partial.CanResume() || partial.CanSetRate() || partial.CanSetVolume() || partial.CanSetVoice() {
		t.Fatal("partial or missing capabilities should not be reported")
	}
}

func TestNotImplementedError(t *testing.T) {
	api := &api{}
	err := api.err(prismErrorNotImplemented)
	if !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("error = %v, want ErrNotImplemented", err)
	}
}
