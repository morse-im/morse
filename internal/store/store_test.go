package store

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func testKey(fill byte) []byte {
	return bytes.Repeat([]byte{fill}, 32)
}

func TestEncryptedStorePersistsAndHidesPlaintext(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "morse.db")
	key := testKey(0x42)

	database, err := Open(ctx, Config{Path: path, Key: key})
	if err != nil {
		t.Fatal(err)
	}
	err = database.SetSetting(ctx, "probe", "secret-value")
	if err != nil {
		t.Fatal(err)
	}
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
	wal, walErr := os.ReadFile(path + "-wal")
	if walErr == nil && bytes.Contains(wal, []byte("secret-value")) {
		t.Fatal("WAL file contains plaintext setting value")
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
