package store

import (
	"path/filepath"
	"testing"
	"time"
)

const (
	editFirst  = "first"
	editSecond = "second"
	editThird  = "third"
)

func TestMessageEditHistory(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, Config{Path: filepath.Join(t.TempDir(), "edits.db"), Key: testKey(0x59)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	date := time.Unix(1900, 0).UTC()
	for _, text := range []string{editFirst, editFirst, editSecond} {
		err = db.SaveMessages(ctx, "a", "me", []MessageRecord{{ID: 7, Text: text, Date: date}})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, text := range []string{editThird, editThird} {
		err = db.EditArchivedMessage(ctx, "a", "me", 7, text)
		if err != nil {
			t.Fatal(err)
		}
	}
	err = db.EditArchivedMessage(ctx, "a", "me", 999, "ignored")
	if err != nil {
		t.Fatal(err)
	}
	edits, err := db.MessageEdits(ctx, "a", "me", 7, 10)
	if err != nil || len(edits) != 2 {
		t.Fatalf("edits = %+v, %v", edits, err)
	}
	if edits[0].Revision != 1 || edits[0].Text != editFirst || edits[0].RecordedAt.IsZero() ||
		edits[1].Revision != 2 || edits[1].Text != editSecond {
		t.Fatalf("edits = %+v", edits)
	}
	other, err := db.MessageEdits(ctx, "b", "me", 7, 10)
	if err != nil || len(other) != 0 {
		t.Fatalf("other account edits = %+v, %v", other, err)
	}
}

func TestMessageEditsRetentionAndValidation(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, Config{Path: filepath.Join(t.TempDir(), "retained.db"), Key: testKey(0x5A)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	date := time.Unix(1900, 0).UTC()
	err = db.SaveMessages(ctx, "a", "me", []MessageRecord{{ID: 7, Text: editFirst, Date: date}})
	if err != nil {
		t.Fatal(err)
	}
	err = db.EditArchivedMessage(ctx, "a", "me", 7, editSecond)
	if err != nil {
		t.Fatal(err)
	}
	err = db.RemoveArchivedMessage(ctx, "a", "me", 7)
	if err != nil {
		t.Fatal(err)
	}
	retained, err := db.MessageEdits(ctx, "a", "me", 7, 1)
	if err != nil || len(retained) != 1 || retained[0].Text != editFirst {
		t.Fatalf("retained edits = %+v, %v", retained, err)
	}
	for _, tc := range []struct {
		account, peer string
		id, limit     int
	}{
		{"bad/id", "me", 7, 10},
		{"a", " ", 7, 10},
		{"a", "me", 0, 10},
		{"a", "me", 7, 0},
		{"a", "me", 7, 101},
	} {
		_, err = db.MessageEdits(ctx, tc.account, tc.peer, tc.id, tc.limit)
		if err == nil {
			t.Fatalf("accepted invalid request %+v", tc)
		}
	}
}
