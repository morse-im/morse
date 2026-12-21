package telegram

import (
	"errors"
	"testing"

	"github.com/gotd/td/tg"
)

func TestLogOut(t *testing.T) {
	cfg, r := actionConfig(t)
	failure := errors.New("denied")
	r.failure = failure
	err := LogOut(t.Context(), cfg)
	if !errors.Is(err, failure) {
		t.Fatalf("error = %v, want %v", err, failure)
	}
	if _, ok := r.last.(*tg.AuthLogOutRequest); !ok {
		t.Fatalf("request = %T, want *tg.AuthLogOutRequest", r.last)
	}
	r.failure = nil
	err = LogOut(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
}
