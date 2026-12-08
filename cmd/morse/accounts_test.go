package main

import (
	"context"
	"encoding/hex"
	"path/filepath"
	"testing"

	"github.com/morse-im/morse/internal/store"
)

func TestFormatLastUsed(t *testing.T) {
	if got := formatLastUsed("2026-12-08T10:00:00Z"); got == "" || got == "2026-12-08T10:00:00Z" {
		t.Fatalf("formatLastUsed = %q", got)
	}
	if got := formatLastUsed("not a time"); got != "not a time" {
		t.Fatalf("invalid formatLastUsed = %q", got)
	}
}

func TestRunAccounts(t *testing.T) {
	ctx := context.Background()
	key := make([]byte, 32)
	for index := range key {
		key[index] = 0x79
	}
	path := filepath.Join(t.TempDir(), "morse.db")
	database, err := store.Open(ctx, store.Config{Path: path, Key: key})
	if err != nil {
		t.Fatal(err)
	}
	err = database.UpsertAccount(ctx, store.Account{ID: "acct-1", DisplayName: "One"})
	if err != nil {
		t.Fatal(err)
	}
	closeErr := database.Close()
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	t.Setenv("MORSE_DB_KEY", hex.EncodeToString(key))
	err = runAccounts([]string{"-db", path})
	if err != nil {
		t.Fatalf("run accounts: %v", err)
	}
}
