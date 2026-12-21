package main

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/morse-im/morse/internal/store"
	"github.com/morse-im/morse/internal/ui"
)

func TestSpeechPreference(t *testing.T) {
	ctx := t.Context()
	svc := &chatService{dbPath: filepath.Join(t.TempDir(), "speech.db")}
	svc.Key = make([]byte, 32)
	db, err := store.Open(ctx, store.Config{Path: svc.dbPath, Key: svc.Key})
	if err != nil {
		t.Fatal(err)
	}
	err = db.UpsertAccount(ctx, store.Account{ID: localAccountID, DisplayName: localDisplayName})
	if err != nil {
		t.Fatal(err)
	}
	err = db.Close()
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()
	settings, err := svc.Speech(ctx, localAccountID)
	if err != nil || settings.AutoRead || len(settings.MutedPeers) != 0 {
		t.Fatalf("default speech = %+v, %v", settings, err)
	}
	err = svc.SaveSpeech(ctx, localAccountID, ui.SpeechSettings{AutoRead: true, MutedPeers: []string{"@team"}})
	if err != nil {
		t.Fatal(err)
	}
	settings, err = svc.Speech(ctx, localAccountID)
	if err != nil || !settings.AutoRead || !slices.Equal(settings.MutedPeers, []string{"@team"}) {
		t.Fatalf("saved speech = %+v, %v", settings, err)
	}
}
