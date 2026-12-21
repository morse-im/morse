package main

import "testing"

func TestDialogOptionsClosed(t *testing.T) {
	s := &chatService{closed: true}
	_, _, err := s.DialogOption(t.Context(), "a", "me", "pin")
	if err == nil || err.Error() != "chat service: closed" {
		t.Fatal(err)
	}
}
