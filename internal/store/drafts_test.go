package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDrafts(t *testing.T) {
	const (
		alice = "alice"
		bob   = "bob"
	)
	ctx := t.Context()
	cfg := Config{Path: filepath.Join(t.TempDir(), "drafts.db"), Key: testKey(0x48)}
	db, err := Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{alice, bob} {
		err := db.UpsertAccount(ctx, Account{ID: id, DisplayName: id})
		if err != nil {
			t.Fatal(err)
		}
	}
	save := func(account, peer string, d Draft) {
		t.Helper()
		err := db.SaveDraft(ctx, account, peer, d)
		if err != nil {
			t.Fatal(err)
		}
	}
	check := func(account, peer string, want Draft) {
		t.Helper()
		got, err := db.LoadDraft(ctx, account, peer)
		if err != nil || got != want {
			t.Fatalf("draft %s/%s = %+v, %v, want %+v", account, peer, got, err, want)
		}
	}
	original := Draft{Text: "  private draft marker\nsecond line  ", ReplyTo: 17}
	save(alice, "@a", Draft{Text: "old"})
	save(alice, "@a", original)
	save(alice, "@b", Draft{ReplyTo: 8})
	save(bob, "@a", Draft{Text: bob})
	db = reopenDraftStore(t, db, cfg, original.Text)
	defer func() { _ = db.Close() }()
	check(alice, "@a", original)
	check(alice, "@b", Draft{ReplyTo: 8})
	save(alice, "@a", Draft{})
	check(alice, "@a", Draft{})
	err = db.RemoveAccount(ctx, alice)
	if err != nil {
		t.Fatal(err)
	}
	err = db.SaveDraft(ctx, alice, "@b", original)
	if !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("late save: %v", err)
	}
	check(alice, "@b", Draft{})
	check(bob, "@a", Draft{Text: bob})
}

func reopenDraftStore(t *testing.T, db *Store, cfg Config, plaintext string) *Store {
	t.Helper()
	err := db.Close()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(cfg.Path)
	if err != nil || bytes.Contains(raw, []byte(plaintext)) {
		t.Fatalf("encrypted draft check failed: %v", err)
	}
	reopened, err := Open(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return reopened
}
