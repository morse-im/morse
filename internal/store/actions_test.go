package store

import (
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestActionArchiveScope(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, Config{Path: filepath.Join(t.TempDir(), "actions.db"), Key: testKey(0x56)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	original := []MessageRecord{{ID: 1, Text: "before", Out: true, Date: time.Unix(100, 0).UTC()}, {ID: 2}}
	keys := []struct{ account, peer string }{{"a", "me"}, {"b", "me"}, {"a", testTeamPeer}}
	for _, key := range keys {
		err = db.SaveMessages(ctx, key.account, key.peer, original)
		if err != nil {
			t.Fatal(err)
		}
	}
	err = db.EditArchivedMessage(ctx, "a", "me", 1, "after")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		err = db.RemoveArchivedMessage(ctx, "a", "me", 2)
		if err != nil {
			t.Fatal(err)
		}
	}
	for i, key := range keys {
		want := original
		if i == 0 {
			want = slices.Clone(original[:1])
			want[0].Text = "after"
		}
		got, err := db.ArchivedMessages(ctx, key.account, key.peer, 10)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("%v archive = %+v, %v, want %+v", key, got, err, want)
		}
	}
}
