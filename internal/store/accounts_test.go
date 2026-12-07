package store

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
)

func TestAccountsRoundTripAndLimit(t *testing.T) {
	ctx := context.Background()
	database, err := Open(ctx, Config{Path: filepath.Join(t.TempDir(), "morse.db"), Key: testKey(0x33)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()

	for index := range 12 {
		err = database.UpsertAccount(ctx, Account{
			ID:          fmt.Sprintf("acct-%02d", index),
			UserID:      int64(index + 1),
			DisplayName: fmt.Sprintf("Account %02d", index),
			Username:    fmt.Sprintf("user%02d", index),
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	err = database.UpsertAccount(ctx, Account{ID: "acct-12", UserID: 13, DisplayName: "Account 12"})
	if !errors.Is(err, ErrAccountLimit) {
		t.Fatalf("13th account error = %v, want ErrAccountLimit", err)
	}
	err = database.UpsertAccount(ctx, Account{ID: "acct-00", UserID: 1, DisplayName: "Renamed Account"})
	if err != nil {
		t.Fatalf("update existing account: %v", err)
	}
	err = database.TouchAccount(ctx, "acct-05")
	if err != nil {
		t.Fatal(err)
	}
	accounts, err := database.ListAccounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(accounts) != 12 {
		t.Fatalf("accounts = %d, want 12", len(accounts))
	}
	if accounts[0].ID != "acct-05" {
		t.Fatalf("most recent account = %q, want acct-05", accounts[0].ID)
	}
	if accounts[0].DisplayName != "Account 05" {
		t.Fatalf("display name = %q", accounts[0].DisplayName)
	}
}
