package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

const (
	testTeamPeer     = "@team"
	otherArchivePeer = "@other"
)

func TestArchiveRoundTrip(t *testing.T) {
	ctx := context.Background()
	database, err := Open(ctx, Config{Path: filepath.Join(t.TempDir(), "morse.db"), Key: testKey(0x77)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()

	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	err = database.SaveChats(ctx, "acct-1", []ChatRecord{
		{Peer: testTeamPeer, Title: "Team", Kind: "channel", Unread: 2, UpdatedAt: now},
		{Peer: otherArchivePeer, Title: "Other", Kind: "user", UpdatedAt: now.Add(-time.Hour)},
	})
	if err != nil {
		t.Fatal(err)
	}
	chats, err := database.ArchivedChats(ctx, "acct-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(chats) != 2 || chats[0].Peer != testTeamPeer || chats[0].Unread != 2 {
		t.Fatalf("chats = %+v", chats)
	}

	err = database.SaveMessages(ctx, "acct-1", testTeamPeer, []MessageRecord{
		{ID: 1, Text: "one", Date: now},
		{ID: 2, Text: "two", Out: true, Date: now.Add(time.Minute)},
		{ID: 3, Text: "three", Date: now.Add(2 * time.Minute)},
	})
	if err != nil {
		t.Fatal(err)
	}
	messages, err := database.ArchivedMessages(ctx, "acct-1", testTeamPeer, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 2 || messages[0].ID != 2 || messages[1].ID != 3 {
		t.Fatalf("messages = %+v", messages)
	}
	if !messages[0].Out {
		t.Fatal("outgoing flag was not preserved")
	}

	err = database.SaveMessages(ctx, "acct-1", testTeamPeer, []MessageRecord{
		{ID: 2, Text: "edited", Out: true, Date: now.Add(time.Minute)},
	})
	if err != nil {
		t.Fatal(err)
	}
	messages, err = database.ArchivedMessages(ctx, "acct-1", testTeamPeer, 10)
	if err != nil {
		t.Fatal(err)
	}
	if messages[1].Text != "edited" {
		t.Fatalf("edited message = %+v", messages[1])
	}
}

func TestArchiveLimitValidation(t *testing.T) {
	ctx := context.Background()
	database, err := Open(ctx, Config{Path: filepath.Join(t.TempDir(), "morse.db"), Key: testKey(0x78)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	_, err = database.ArchivedMessages(ctx, "acct-1", testTeamPeer, 0)
	if err == nil {
		t.Fatal("zero archive limit accepted")
	}
	err = database.SaveMessages(ctx, "acct-1", "", nil)
	if err == nil {
		t.Fatal("empty archive peer accepted")
	}
}
