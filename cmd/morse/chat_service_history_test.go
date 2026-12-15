package main

import (
	"path/filepath"
	"testing"

	"github.com/morse-im/morse/internal/store"
)

func TestHistoryOfflineBefore(t *testing.T) {
	ctx := t.Context()
	db, err := store.Open(ctx, store.Config{Path: filepath.Join(t.TempDir(), "history.db"), Key: make([]byte, 32)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	err = db.SaveMessages(ctx, "acct-1", "@team", []store.MessageRecord{{ID: 2, Out: true}, {ID: 4}, {ID: 5}})
	if err != nil {
		t.Fatal(err)
	}
	// Missing API credentials force a local failure before any network request.
	service := &chatService{}
	messages, err := service.history(ctx, db, "acct-1", "@team", 51, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 1 || messages[0].ID != 2 || !messages[0].Out {
		t.Fatalf("messages = %+v", messages)
	}
	_, err = service.history(ctx, db, "acct-1", "@team", 51, 2)
	if err == nil {
		t.Fatal("missing cache masked Telegram error")
	}
}
