package store

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestSpeechSettings(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, Config{Path: filepath.Join(t.TempDir(), "speech.db"), Key: testKey(0x5B)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	settings, err := db.Speech(ctx, "work")
	if err != nil || settings.AutoRead || len(settings.MutedPeers) != 0 {
		t.Fatalf("defaults = %+v, %v", settings, err)
	}
	err = db.SaveSpeech(ctx, "work", SpeechSettings{AutoRead: true, MutedPeers: []string{" @team ", otherArchivePeer, "@team"}})
	if err != nil {
		t.Fatal(err)
	}
	settings, err = db.Speech(ctx, "work")
	if err != nil || !settings.AutoRead || !slices.Equal(settings.MutedPeers, []string{otherArchivePeer, "@team"}) {
		t.Fatalf("saved = %+v, %v", settings, err)
	}
	other, err := db.Speech(ctx, "personal")
	if err != nil || other.AutoRead || len(other.MutedPeers) != 0 {
		t.Fatalf("other account = %+v, %v", other, err)
	}
	err = db.SaveSpeech(ctx, "work", SpeechSettings{})
	if err != nil {
		t.Fatal(err)
	}
	settings, err = db.Speech(ctx, "work")
	if err != nil || settings.AutoRead || len(settings.MutedPeers) != 0 {
		t.Fatalf("cleared = %+v, %v", settings, err)
	}
	for _, bad := range []struct {
		account string
		peers   []string
	}{{"bad/id", nil}, {"work", []string{" "}}} {
		err = db.SaveSpeech(ctx, bad.account, SpeechSettings{MutedPeers: bad.peers})
		if err == nil {
			t.Fatalf("accepted invalid speech settings %+v", bad)
		}
	}
	_, err = db.Speech(ctx, "bad/id")
	if err == nil {
		t.Fatal("accepted invalid account")
	}
}
