package telegram

import (
	"context"
	"testing"

	"github.com/gotd/td/tg"
)

func TestHistoryPageFillsAcrossFilteredBatches(t *testing.T) {
	batches := [][]tg.MessageClass{
		{&tg.Message{ID: 10}, &tg.MessageService{ID: 9}, &tg.MessageEmpty{ID: 8}},
		{&tg.MessageService{ID: 7}, &tg.MessageService{ID: 6}, &tg.MessageService{ID: 5}},
		{&tg.Message{ID: 4}, &tg.Message{ID: 3}, &tg.Message{ID: 2}},
	}
	offsets := []int{0, 8, 5}
	calls := 0
	get := func(_ context.Context, req *tg.MessagesGetHistoryRequest) (tg.MessagesMessagesClass, error) {
		if calls >= len(batches) || req.OffsetID != offsets[calls] || req.Limit != 3 {
			t.Fatalf("unexpected request %d: %+v", calls, req)
		}
		calls++
		return &tg.MessagesMessagesSlice{Messages: batches[calls-1]}, nil
	}
	messages, err := historyPage(t.Context(), tg.MessagesGetHistoryRequest{Limit: 3}, get)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 3 || messages[0].ID != 3 || messages[1].ID != 4 || messages[2].ID != 10 {
		t.Fatalf("messages = %+v", messages)
	}
}

func TestHistoryPageStopsOnRepeatedBatch(t *testing.T) {
	calls := 0
	get := func(_ context.Context, req *tg.MessagesGetHistoryRequest) (tg.MessagesMessagesClass, error) {
		calls++
		if calls > 2 {
			t.Fatalf("repeated cursor %d", req.OffsetID)
		}
		return &tg.MessagesMessages{Messages: []tg.MessageClass{&tg.Message{ID: 9}, &tg.MessageService{ID: 8}}}, nil
	}
	messages, err := historyPage(t.Context(), tg.MessagesGetHistoryRequest{Limit: 2, OffsetID: 10}, get)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(messages) != 1 || messages[0].ID != 9 {
		t.Fatalf("calls = %d, messages = %+v", calls, messages)
	}
}
