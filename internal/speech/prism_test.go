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

func TestNotImplementedError(t *testing.T) {
	api := &api{}
	err := api.err(prismErrorNotImplemented)
	if !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("error = %v, want ErrNotImplemented", err)
	}
}
