package telegram

import "github.com/gotd/td/tg"

type authorNames map[peerKey]string

func historyAuthors(batch tg.ModifiedMessagesMessages) authorNames {
	names := make(authorNames)
	for _, item := range batch.GetUsers() {
		if user, ok := item.(*tg.User); ok {
			names[peerKey{kind: peerKindUser, id: user.ID}] = userTitle(user)
		}
	}
	for _, item := range batch.GetChats() {
		switch chat := item.(type) {
		case *tg.Chat:
			names[peerKey{kind: peerKindChat, id: chat.ID}] = chat.Title
		case *tg.Channel:
			names[peerKey{kind: peerKindChannel, id: chat.ID}] = chat.Title
		}
	}
	return names
}

func (names authorNames) name(message *tg.Message) string {
	if message.PostAuthor != "" {
		return message.PostAuthor
	}
	if message.FromID == nil && message.Post {
		return names[dialogPeerKey(message.PeerID)]
	}
	return names[dialogPeerKey(message.FromID)]
}
