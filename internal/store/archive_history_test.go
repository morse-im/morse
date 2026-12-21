package store

import (
	"path/filepath"
	"testing"
)

func TestArchivedMessagesBefore(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, Config{Path: filepath.Join(t.TempDir(), "history.db"), Key: testKey(0x56)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	err = db.SaveMessages(ctx, "acct-1", testTeamPeer, []MessageRecord{{ID: 1}, {ID: 3}, {ID: 5}, {ID: 7}, {ID: 8}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ before, first, last int }{{0, 7, 8}, {7, 3, 5}, {6, 3, 5}} {
		messages, err := db.ArchivedMessagesBefore(ctx, "acct-1", testTeamPeer, 2, tc.before)
		if err != nil {
			t.Fatal(err)
		}
		if len(messages) != 2 || messages[0].ID != tc.first || messages[1].ID != tc.last {
			t.Fatalf("before %d: %+v", tc.before, messages)
		}
	}
	_, err = db.ArchivedMessagesBefore(ctx, "acct-1", testTeamPeer, 2, -1)
	if err == nil {
		t.Fatal("negative cursor accepted")
	}
}
