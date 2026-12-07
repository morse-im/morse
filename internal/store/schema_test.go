package store

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestRejectsNewerSchema(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "newer.db")
	database, err := Open(ctx, Config{Path: path, Key: testKey(0x55)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = database.db.ExecContext(ctx, "INSERT INTO schema_migrations(version, applied_at) VALUES (5, datetime('now'))")
	if err != nil {
		t.Fatal(err)
	}
	closeErr := database.Close()
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	_, err = Open(ctx, Config{Path: path, Key: testKey(0x55)})
	if err == nil || !strings.Contains(err.Error(), "newer than supported") {
		t.Fatalf("Open error = %v, want newer-schema rejection", err)
	}
}

func TestMigrationBackfillDoesNotExceedLimit(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "full.db")
	database, err := Open(ctx, Config{Path: path, Key: testKey(0x66)})
	if err != nil {
		t.Fatal(err)
	}
	for index := range 12 {
		err = database.UpsertAccount(ctx, Account{
			ID:          fmt.Sprintf("acct-%02d", index),
			UserID:      int64(index + 1),
			DisplayName: fmt.Sprintf("Account %02d", index),
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	err = database.SaveSession(ctx, "orphan", []byte("session"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = database.db.ExecContext(ctx, "DELETE FROM schema_migrations WHERE version >= 4")
	if err != nil {
		t.Fatal(err)
	}
	closeErr := database.Close()
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	database, err = Open(ctx, Config{Path: path, Key: testKey(0x66)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	accounts, err := database.ListAccounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(accounts) != 12 {
		t.Fatalf("accounts = %d, want 12", len(accounts))
	}
	for _, account := range accounts {
		if account.ID == "orphan" {
			t.Fatal("orphan account was backfilled past the limit")
		}
	}
}
