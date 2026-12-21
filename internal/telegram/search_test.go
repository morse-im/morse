package telegram

import (
	"context"
	"fmt"
	"testing"

	"github.com/gotd/td/tg"
)

func TestSearchPage(t *testing.T) {
	const query = "needle"
	peer := &tg.InputPeerChat{ChatID: 12}
	calls := 0
	rows, err := searchPage(t.Context(), peer, query, 3, 90, func(_ context.Context, req *tg.MessagesSearchRequest) (tg.MessagesMessagesClass, error) {
		calls++
		if req.Peer != peer || req.Q != query || req.Limit != 3 {
			t.Fatalf("wrong search: %+v", req)
		}
		if _, ok := req.Filter.(*tg.InputMessagesFilterEmpty); !ok {
			t.Fatalf("filter %T", req.Filter)
		}
		switch req.OffsetID {
		case 90:
			return &tg.MessagesMessagesSlice{Messages: []tg.MessageClass{&tg.Message{ID: 89, Message: query}, &tg.MessageService{ID: 81}, &tg.MessageEmpty{ID: 79}}}, nil
		case 79:
			return &tg.MessagesChannelMessages{Messages: []tg.MessageClass{&tg.Message{ID: 79}, &tg.Message{ID: 78}, &tg.Message{ID: 61, Out: true}}}, nil
		default:
			return nil, fmt.Errorf("unexpected cursor %d", req.OffsetID)
		}
	})
	if err != nil || calls != 2 || len(rows) != 3 || rows[0].ID != 89 || rows[0].Text != query || rows[1].ID != 78 || rows[2].ID != 61 || !rows[2].Out {
		t.Fatalf("got %+v, %v after %d calls", rows, err, calls)
	}
}
