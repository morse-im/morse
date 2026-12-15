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
	var version int
	err = database.db.QueryRowContext(ctx, "SELECT MAX(version) FROM schema_migrations").Scan(&version)
	if err != nil {
		t.Fatal(err)
	}
	if version != 5 {
		t.Fatalf("schema version = %d, want 5", version)
	}
}

func TestRemoveAccount(t *testing.T) {
	ctx := context.Background()
	database, err := Open(ctx, Config{Path: filepath.Join(t.TempDir(), "morse.db"), Key: testKey(0x34)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()

	err = database.UpsertAccount(ctx, Account{ID: "acct-1", DisplayName: "One"})
	if err != nil {
		t.Fatal(err)
	}
	err = database.SaveSession(ctx, "acct-1", []byte("session"))
	if err != nil {
		t.Fatal(err)
	}
	err = database.RemoveAccount(ctx, "acct-1")
	if err != nil {
		t.Fatalf("remove account: %v", err)
	}
	accounts, err := database.ListAccounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(accounts) != 0 {
		t.Fatalf("accounts = %d, want 0", len(accounts))
	}
	err = database.RemoveAccount(ctx, "acct-1")
	if !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("second removal error = %v, want ErrAccountNotFound", err)
	}
}

func TestRemoveAccountArchive(t *testing.T) {
	ctx := t.Context()
	database, err := Open(ctx, Config{Path: filepath.Join(t.TempDir(), "morse.db"), Key: testKey(0x35)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()

	ids := []string{"acct_1", "acct_10", "acct-1", "ACCT_1"}
	for _, id := range ids {
		seedAccountArchive(t, database, id)
	}
	err = database.RemoveAccount(ctx, ids[0])
	if err != nil {
		t.Fatal(err)
	}
	checkAccountArchive(t, database, ids[0], 0)
	for _, id := range ids[1:] {
		checkAccountArchive(t, database, id, 1)
	}
}

func TestRemoveAccountRollback(t *testing.T) {
	ctx := t.Context()
	database, err := Open(ctx, Config{Path: filepath.Join(t.TempDir(), "morse.db"), Key: testKey(0x36)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	const id = "rollback"
	seedAccountArchive(t, database, id)
	_, err = database.db.ExecContext(ctx, `CREATE TRIGGER block_peer_delete BEFORE DELETE ON settings
		BEGIN SELECT RAISE(ABORT, 'blocked peer deletion'); END`)
	if err != nil {
		t.Fatal(err)
	}
	err = database.RemoveAccount(ctx, id)
	if err == nil {
		t.Fatal("removal succeeded despite blocked peer deletion")
	}
	checkAccountArchive(t, database, id, 1)
}

func seedAccountArchive(t *testing.T, database *Store, id string) {
	t.Helper()
	ctx := t.Context()
	err := database.UpsertAccount(ctx, Account{ID: id, DisplayName: id})
	if err != nil {
		t.Fatal(err)
	}
	err = database.SaveSession(ctx, id, []byte(id))
	if err != nil {
		t.Fatal(err)
	}
	err = database.SaveChats(ctx, id, []ChatRecord{{Peer: "user:1", Title: id, Kind: "user"}})
	if err != nil {
		t.Fatal(err)
	}
	err = database.SaveMessages(ctx, id, "user:1", []MessageRecord{{ID: 1, Text: id}})
	if err != nil {
		t.Fatal(err)
	}
	for _, peer := range []string{"user:1", "channel:2"} {
		err = database.SetSetting(ctx, "telegram.peer:"+id+":"+peer, id)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func checkAccountArchive(t *testing.T, database *Store, id string, want int) {
	t.Helper()
	var account, session, chats, messages, peers int
	err := database.db.QueryRowContext(t.Context(), `SELECT
		(SELECT count(*) FROM accounts WHERE account_id = ?1),
		(SELECT count(*) FROM sessions WHERE account_id = ?1),
		(SELECT count(*) FROM archived_chats WHERE account_id = ?1),
		(SELECT count(*) FROM archived_messages WHERE account_id = ?1),
		(SELECT count(*) FROM settings WHERE key IN (?2, ?3))`,
		id, "telegram.peer:"+id+":user:1", "telegram.peer:"+id+":channel:2").Scan(&account, &session, &chats, &messages, &peers)
	if err != nil {
		t.Fatal(err)
	}
	if account != want || session != want || chats != want || messages != want || peers != 2*want {
		t.Errorf("%s: accounts=%d sessions=%d chats=%d messages=%d peers=%d, want %d each and %d peers",
			id, account, session, chats, messages, peers, want, 2*want)
	}
}

func TestMigrationBackfillsLegacySessions(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy.db")
	database, err := Open(ctx, Config{Path: path, Key: testKey(0x44)})
	if err != nil {
		t.Fatal(err)
	}
	err = database.SaveSession(ctx, "legacy", []byte("session"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = database.db.ExecContext(ctx, "DELETE FROM accounts")
	if err != nil {
		t.Fatal(err)
	}
	_, err = database.db.ExecContext(ctx, "DELETE FROM schema_migrations WHERE version >= 3")
	if err != nil {
		t.Fatal(err)
	}
	err = database.Close()
	if err != nil {
		t.Fatal(err)
	}

	database, err = Open(ctx, Config{Path: path, Key: testKey(0x44)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	accounts, err := database.ListAccounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(accounts) != 1 || accounts[0].ID != "legacy" {
		t.Fatalf("backfilled accounts = %+v, want legacy", accounts)
	}
}
