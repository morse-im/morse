package main

import "testing"

func TestActionsClosed(t *testing.T) {
	s := &chatService{closed: true}
	ctx := t.Context()
	for _, err := range []error{s.Edit(ctx, "a", "me", 5, "new"), s.Delete(ctx, "a", "me", 5, false), s.Forward(ctx, "a", "me", 5, "me"), s.React(ctx, "a", "me", 5, "")} {
		if err == nil || err.Error() != "chat service: closed" {
			t.Fatalf("closed service: %v", err)
		}
	}
}
