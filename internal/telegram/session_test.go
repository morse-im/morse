package telegram

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/gotd/td/session"
	"github.com/morse-im/morse/internal/store"
)

func TestEncryptedStorageRoundTrip(t *testing.T) {
	ctx := context.Background()
	database, err := store.Open(ctx, store.Config{
		Path: filepath.Join(t.TempDir(), "telegram.db"),
		Key:  make([]byte, 32),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })

	storage := newEncryptedStorage(database, "default")
	_, err = storage.LoadSession(ctx)
	if !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("empty session error = %v, want session.ErrNotFound", err)
	}

	err = storage.StoreSession(ctx, []byte("session-blob"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := storage.LoadSession(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "session-blob" {
		t.Fatalf("session = %q, want %q", data, "session-blob")
	}

	err = storage.StoreSession(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = storage.LoadSession(ctx)
	if !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("cleared session error = %v, want session.ErrNotFound", err)
	}
}
