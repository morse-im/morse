package main

import (
	"testing"
	"time"

	"github.com/morse-im/morse/internal/store"
	"github.com/morse-im/morse/internal/ui"
)

func TestMergeDeletedMessages(t *testing.T) {
	live := []ui.Message{{ID: 10, Text: "live"}, {ID: 30, Text: "newer"}}
	deleted := []store.MessageRecord{
		{ID: 20, Text: "gone", Out: true, Deleted: true, Date: time.Unix(1700, 0)},
		{ID: 5, Text: "too old", Deleted: true},
		{ID: 30, Text: "duplicate", Deleted: true},
	}
	merged := mergeDeletedMessages(live, deleted, 0)
	if len(merged) != 3 || merged[0].ID != 10 || merged[1].ID != 20 || merged[2].ID != 30 || merged[1].Text != "gone" || !merged[1].Deleted || !merged[1].Out {
		t.Fatalf("merged = %+v", merged)
	}
	if page := mergeDeletedMessages(nil, deleted, 30); len(page) != 2 || page[0].ID != 5 || page[1].ID != 20 {
		t.Fatalf("deleted page = %+v", page)
	}
}
