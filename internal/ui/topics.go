package ui

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	"github.com/morse-im/morse/web/templates"
)

// Topic is one forum topic shown in the workspace.
type Topic struct {
	ID     int
	Title  string
	Unread int
	Closed bool
	Pinned bool
	Hidden bool
}

// TopicService exposes Telegram forum topics for a peer.
type TopicService interface {
	Topics(ctx context.Context, accountID, peer string, limit int) ([]Topic, error)
	TopicHistory(ctx context.Context, accountID, peer string, topicID, limit, beforeID int) ([]Message, error)
	SendTopic(ctx context.Context, accountID, peer, text string, topicID int) error
}

func parseTopicID(raw string) (int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, true
	}
	id, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || id < 1 {
		return 0, false
	}
	return int(id), true
}

func loadTopics(ctx context.Context, view *templates.ChatsView, cfg Config, active, peer string) {
	service, ok := cfg.Chats.(TopicService)
	if !ok {
		view.Error = "Forum topics are unavailable."
		return
	}
	rows, err := service.Topics(ctx, active, peer, historyBatch)
	if err != nil {
		view.Error = "Could not load forum topics. Check the chat and the account session."
		return
	}
	view.Peer = peer
	view.PeerTitle = peer
	view.TopicsVisible = true
	view.TopicsURL = "/chats?peer=" + url.QueryEscape(peer) + "&topics=1"
	view.Topics = make([]templates.Topic, 0, len(rows))
	for _, topic := range rows {
		view.Topics = append(view.Topics, templates.Topic{
			ID:     topic.ID,
			Title:  topic.Title,
			Href:   "/chats?peer=" + url.QueryEscape(peer) + "&topic=" + strconv.Itoa(topic.ID),
			Unread: topic.Unread,
			Closed: topic.Closed,
			Pinned: topic.Pinned,
		})
	}
}
