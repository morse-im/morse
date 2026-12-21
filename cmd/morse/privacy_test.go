package main

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/morse-im/morse/internal/store"
	"github.com/morse-im/morse/internal/ui"
)

func TestGhostModePreference(t *testing.T) {
	ctx := t.Context()
	svc := &chatService{dbPath: filepath.Join(t.TempDir(), "privacy.db")}
	svc.Key = make([]byte, 32)
	db, err := store.Open(ctx, store.Config{Path: svc.dbPath, Key: svc.Key})
	if err != nil {
		t.Fatal(err)
	}
	err = db.UpsertAccount(ctx, store.Account{ID: "local", DisplayName: "Local"})
	if err != nil {
		t.Fatal(err)
	}
	err = db.Close()
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()
	prefs, err := svc.Privacy(ctx, "local")
	if err != nil || prefs.GhostMode {
		t.Fatalf("default privacy = %+v, %v", prefs, err)
	}
	err = svc.SavePrivacy(ctx, "local", ui.PrivacySettings{GhostMode: true})
	if err != nil {
		t.Fatal(err)
	}
	prefs, err = svc.Privacy(ctx, "local")
	if err != nil || !prefs.GhostMode {
		t.Fatalf("saved privacy = %+v, %v", prefs, err)
	}
	err = svc.MarkRead(ctx, "local", "@team")
	if !errors.Is(err, ui.ErrGhostMode) {
		t.Fatalf("mark read error = %v, want ErrGhostMode", err)
	}
}
