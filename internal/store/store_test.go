package store

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func testKey(fill byte) []byte {
	return bytes.Repeat([]byte{fill}, 32)
}

func assertEncryptedWAL(t *testing.T, path, secret string) {
	t.Helper()
	wal, err := os.ReadFile(path + "-wal")
	if err != nil {
		t.Fatalf("read WAL: %v", err)
	}
	if bytes.Contains(wal, []byte(secret)) {
		t.Fatal("WAL file contains plaintext data")
	}
}

func TestEncryptedStorePersistsAndHidesPlaintext(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "morse.db")
	key := testKey(0x42)

	database, err := Open(ctx, Config{Path: path, Key: key})
	if err != nil {
		t.Fatal(err)
	}
	_, err = database.db.ExecContext(ctx, "PRAGMA wal_autocheckpoint=0")
	if err != nil {
		t.Fatal(err)
	}
	err = database.SetSetting(ctx, "probe", "secret-value")
	if err != nil {
		t.Fatal(err)
	}
	assertEncryptedWAL(t, path, "secret-value")
	err = database.Close()
	if err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.HasPrefix(raw, []byte("SQLite format 3\x00")) {
		t.Fatal("database file has a plaintext SQLite header")
	}
	if bytes.Contains(raw, []byte("secret-value")) {
		t.Fatal("database file contains plaintext setting value")
	}
	database, err = Open(ctx, Config{Path: path, Key: key})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()

	value, err := database.Setting(ctx, "probe")
	if err != nil {
		t.Fatal(err)
	}
	if value != "secret-value" {
		t.Fatalf("value = %q, want %q", value, "secret-value")
	}
}

func TestEncryptedStoreHidesSession(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "morse.db")
	database, err := Open(ctx, Config{Path: path, Key: testKey(0x52)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = database.db.ExecContext(ctx, "PRAGMA wal_autocheckpoint=0")
	if err != nil {
		t.Fatal(err)
	}
	err = database.SaveSession(ctx, "probe-account", []byte("session-secret"))
	if err != nil {
		t.Fatal(err)
	}
	assertEncryptedWAL(t, path, "session-secret")
	err = database.Close()
	if err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("session-secret")) {
		t.Fatal("database file contains plaintext session data")
	}

	database, err = Open(ctx, Config{Path: path, Key: testKey(0x52)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	session, err := database.LoadSession(ctx, "probe-account")
	if err != nil {
		t.Fatal(err)
	}
	if string(session) != "session-secret" {
		t.Fatalf("session = %q, want %q", session, "session-secret")
	}
}

func TestSessionStorageRoundTrip(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "morse.db")
	database, err := Open(ctx, Config{Path: path, Key: testKey(0x51)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })

	_, err = database.LoadSession(ctx, "work")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing session error = %v, want ErrNotFound", err)
	}

	err = database.SaveSession(ctx, "work", []byte("first-session"))
	if err != nil {
		t.Fatal(err)
	}
	err = database.SaveSession(ctx, "work", []byte("second-session"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := database.LoadSession(ctx, "work")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "second-session" {
		t.Fatalf("session = %q, want %q", data, "second-session")
	}
}

func TestEncryptedStoreRejectsWrongKey(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "morse.db")
	database, err := Open(ctx, Config{Path: path, Key: testKey(0x42)})
	if err != nil {
		t.Fatal(err)
	}
	err = database.SetSetting(ctx, "probe", "value")
	if err != nil {
		t.Fatal(err)
	}
	err = database.Close()
	if err != nil {
		t.Fatal(err)
	}

	database, err = Open(ctx, Config{Path: path, Key: testKey(0x43)})
	if err == nil {
		_ = database.Close()
		t.Fatal("opened an encrypted database with the wrong key")
	}
}

func TestOpenRejectsWrongKeyLength(t *testing.T) {
	_, err := Open(context.Background(), Config{Path: filepath.Join(t.TempDir(), "morse.db"), Key: []byte("short")})
	if err == nil {
		t.Fatal("accepted a short encryption key")
	}
}
