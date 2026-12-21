package store

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestPrivacySettings(t *testing.T) {
	ctx := t.Context()
	cfg := Config{Path: filepath.Join(t.TempDir(), "privacy.db"), Key: testKey(0x49)}
	db, err := Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	settings, err := db.Privacy(ctx, "work")
	if err != nil || settings.GhostMode {
		t.Fatalf("defaults = %+v, %v", settings, err)
	}
	err = db.SavePrivacy(ctx, "work", PrivacySettings{GhostMode: true})
	if err != nil {
		t.Fatal(err)
	}
	settings, err = db.Privacy(ctx, "work")
	if err != nil || !settings.GhostMode {
		t.Fatalf("saved = %+v, %v", settings, err)
	}
	other, err := db.Privacy(ctx, "personal")
	if err != nil || other.GhostMode {
		t.Fatalf("other account = %+v, %v", other, err)
	}
	if _, err = db.Privacy(ctx, "bad/id"); err == nil {
		t.Fatal("accepted invalid account id")
	}
	if err = db.SavePrivacy(ctx, "work", PrivacySettings{}); err != nil {
		t.Fatal(err)
	}
	settings, err = db.Privacy(ctx, "work")
	if err != nil || settings.GhostMode {
		t.Fatalf("cleared = %+v, %v", settings, err)
	}
	err = db.Close()
	if err != nil && !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}
