package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestPreservedDeletedMessage(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, Config{Path: filepath.Join(t.TempDir(), "deleted.db"), Key: testKey(0x57)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	date := time.Unix(1700, 0).UTC()
	records := []MessageRecord{
		{ID: 1, Text: "keep", Date: date},
		{ID: 2, Text: "secret", Out: true, Date: date},
	}
	for _, account := range []string{"a", "b"} {
		err = db.SaveMessages(ctx, account, "me", records)
		if err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		err = db.RemoveArchivedMessage(ctx, "a", "me", 2)
		if err != nil {
			t.Fatal(err)
		}
	}
	archived, err := db.ArchivedMessages(ctx, "a", "me", 10)
	if err != nil || len(archived) != 1 || archived[0].ID != 1 || archived[0].Deleted {
		t.Fatalf("active archive = %+v, %v", archived, err)
	}
	deleted, err := db.DeletedMessagesBefore(ctx, "a", "me", 10, 0)
	if err != nil || len(deleted) != 1 {
		t.Fatalf("deleted = %+v, %v", deleted, err)
	}
	want := MessageRecord{ID: 2, Text: "secret", Out: true, Date: date, Deleted: true}
	if deleted[0].ID != want.ID || deleted[0].Text != want.Text || deleted[0].Out != want.Out || !deleted[0].Deleted || !deleted[0].Date.Equal(want.Date) {
		t.Fatalf("deleted message = %+v, want %+v", deleted[0], want)
	}
	other, err := db.DeletedMessagesBefore(ctx, "b", "me", 10, 0)
	if err != nil || len(other) != 0 {
		t.Fatalf("other account deleted = %+v, %v", other, err)
	}
}

func TestDeletedMessagesFiltering(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, Config{Path: filepath.Join(t.TempDir(), "filter.db"), Key: testKey(0x58)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	date := time.Unix(1800, 0).UTC()
	records := []MessageRecord{{ID: 2, Text: "two", Date: date}, {ID: 3, Text: "three", Date: date}}
	err = db.SaveMessages(ctx, "a", "me", records)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{2, 3} {
		err = db.RemoveArchivedMessage(ctx, "a", "me", id)
		if err != nil {
			t.Fatal(err)
		}
	}
	page, err := db.DeletedMessagesBefore(ctx, "a", "me", 10, 3)
	if err != nil || len(page) != 1 || page[0].ID != 2 {
		t.Fatalf("before filter = %+v, %v", page, err)
	}
	all, err := db.DeletedMessagesBefore(ctx, "a", "me", 10, 0)
	if err != nil || len(all) != 2 || all[0].ID != 2 || all[1].ID != 3 {
		t.Fatalf("all deleted = %+v, %v", all, err)
	}
	limited, err := db.DeletedMessagesBefore(ctx, "a", "me", 1, 0)
	if err != nil || len(limited) != 1 || limited[0].ID != 3 {
		t.Fatalf("limited deleted = %+v, %v", limited, err)
	}
	_, err = db.DeletedMessagesBefore(ctx, "a", "me", 0, 0)
	if err == nil {
		t.Fatal("accepted empty limit")
	}
	_, err = db.DeletedMessagesBefore(ctx, "a", " ", 10, 0)
	if err == nil {
		t.Fatal("accepted blank peer")
	}
}
