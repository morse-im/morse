package telegram

import (
	"context"
	"errors"
	"math"
	"strings"

	"github.com/gotd/td/tg"
)

// Topic identifies a forum thread within its parent peer.
type Topic struct {
	ID     int
	Title  string
	Unread int
	Closed bool
	Pinned bool
	Hidden bool
}

// Topics returns the first page in Telegram's forum order.
func Topics(ctx context.Context, cfg Config, peer string, limit int) ([]Topic, error) {
	peer = strings.TrimSpace(peer)
	if peer == "" || limit < 1 || limit > 100 {
		return nil, errors.New("telegram: invalid forum request")
	}
	var rows []Topic
	err := Run(ctx, cfg, func(ctx context.Context, api *tg.Client, _ *tg.User) error {
		input, err := resolvePeer(ctx, api, peer, cfg)
		if err != nil {
			return err
		}
		page, err := api.MessagesGetForumTopics(ctx, &tg.MessagesGetForumTopicsRequest{Peer: input, Limit: limit})
		if err != nil {
			return err
		}
		for _, item := range page.Topics {
			if topic, ok := item.(*tg.ForumTopic); ok {
				rows = append(rows, Topic{ID: topic.ID, Title: topic.Title, Unread: topic.UnreadCount, Closed: topic.Closed, Pinned: topic.Pinned, Hidden: topic.Hidden})
			}
		}
		return nil
	})
	return rows, err
}

// TopicHistory returns replies oldest first, excluding beforeID when supplied.
func TopicHistory(ctx context.Context, cfg Config, peer string, topicID, limit, beforeID int) ([]Message, error) {
	if limit < 1 || limit > 100 || beforeID < 0 || beforeID > math.MaxInt32 {
		return nil, errors.New("telegram: invalid topic history page")
	}
	var rows []Message
	err := runAction(ctx, cfg, peer, topicID, func(ctx context.Context, api *tg.Client, input tg.InputPeerClass, _ int64) error {
		var err error
		rows, err = historyPage(ctx, tg.MessagesGetHistoryRequest{Peer: input, Limit: limit, OffsetID: beforeID}, func(ctx context.Context, page *tg.MessagesGetHistoryRequest) (tg.MessagesMessagesClass, error) {
			return api.MessagesGetReplies(ctx, &tg.MessagesGetRepliesRequest{Peer: page.Peer, MsgID: topicID, Limit: page.Limit, OffsetID: page.OffsetID})
		})
		return err
	})
	return rows, err
}

// SendTopic posts to the topic root. General (ID 1) has no root to reply to.
func SendTopic(ctx context.Context, cfg Config, peer, text string, topicID int) error {
	return SendTopicOptions(ctx, cfg, peer, text, topicID, SendOptions{})
}

// SendTopicOptions posts to the topic root with optional delivery behavior.
func SendTopicOptions(ctx context.Context, cfg Config, peer, text string, topicID int, options SendOptions) error {
	if topicID < 1 || topicID > math.MaxInt32 {
		return errors.New("telegram: invalid topic id")
	}
	if topicID == 1 {
		return SendTextOptions(ctx, cfg, peer, text, options)
	}
	return SendReplyOptions(ctx, cfg, peer, text, topicID, options)
}
