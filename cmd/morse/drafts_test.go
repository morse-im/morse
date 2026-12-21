package main

import (
	"path/filepath"
	"testing"

	"github.com/morse-im/morse/internal/store"
	"github.com/morse-im/morse/internal/ui"
)

func TestOfflineDraft(t *testing.T) {
	ctx := t.Context()
	svc := &chatService{dbPath: filepath.Join(t.TempDir(), "drafts.db")}
	svc.Key = make([]byte, 32)
	db, err := store.Open(ctx, store.Config{Path: svc.dbPath, Key: svc.Key})
	if err != nil {
		t.Fatal(err)
	}
	err = db.UpsertAccount(ctx, store.Account{ID: "local", DisplayName: localDisplayName})
	if err != nil {
		t.Fatal(err)
	}
	err = db.Close()
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()
	want := ui.Draft{Text: "offline", ReplyTo: 4}
	err = svc.SaveDraft(ctx, "local", "@team", want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.LoadDraft(ctx, "local", "@team")
	if err != nil || got != want {
		t.Fatalf("draft = %+v, %v", got, err)
	}
}
