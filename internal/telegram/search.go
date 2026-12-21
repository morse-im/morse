package telegram

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/gotd/td/tg"
)

// Search returns matching messages newest first, strictly before beforeID when nonzero.
func Search(ctx context.Context, cfg Config, peer, query string, limit, beforeID int) ([]Message, error) {
	peer, query = strings.TrimSpace(peer), strings.TrimSpace(query)
	if peer == "" || query == "" || limit < 1 || limit > 100 || beforeID < 0 {
		return nil, errors.New("telegram: invalid message search")
	}
	var rows []Message
	err := Run(ctx, cfg, func(ctx context.Context, client *tg.Client, _ *tg.User) error {
		input, err := resolvePeer(ctx, client, peer, cfg)
		if err != nil {
			return err
		}
		rows, err = searchPage(ctx, input, query, limit, beforeID, client.MessagesSearch)
		return err
	})
	return rows, err
}

type searchFunc func(context.Context, *tg.MessagesSearchRequest) (tg.MessagesMessagesClass, error)

func searchPage(ctx context.Context, peer tg.InputPeerClass, query string, limit, beforeID int, search searchFunc) ([]Message, error) {
	// Search and history share the exclusive offset and hidden-message rules.
	rows, err := historyPage(ctx, tg.MessagesGetHistoryRequest{Peer: peer, Limit: limit, OffsetID: beforeID}, func(ctx context.Context, page *tg.MessagesGetHistoryRequest) (tg.MessagesMessagesClass, error) {
		return search(ctx, &tg.MessagesSearchRequest{Peer: page.Peer, Q: query, Filter: &tg.InputMessagesFilterEmpty{}, Limit: page.Limit, OffsetID: page.OffsetID})
	})
	slices.Reverse(rows)
	return rows, err
}
