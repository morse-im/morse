package telegram

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gotd/td/tg"
)

// Basic groups use zero as an account membership marker. Users and channels
// need a full access hash, since minimal entities only work in context.
type peerHashes map[string]int64

type dialogInfo struct{ title, ref string }

func (hashes peerHashes) index(users []tg.UserClass, chats []tg.ChatClass) map[peerKey]dialogInfo {
	peers := make(map[peerKey]dialogInfo, len(users)+len(chats))
	for _, item := range users {
		user, ok := item.(*tg.User)
		if !ok {
			continue
		}
		key := peerKey{kind: peerKindUser, id: user.ID}
		if user.Self {
			peers[key] = dialogInfo{title: "Saved Messages", ref: "me"}
			continue
		}
		peers[key] = dialogInfo{title: userTitle(user), ref: hashes.reference(key, user.Username, user.AccessHash, user.Min)}
	}
	for _, item := range chats {
		switch chat := item.(type) {
		case *tg.Chat:
			key := peerKey{kind: peerKindChat, id: chat.ID}
			peers[key] = dialogInfo{title: chat.Title, ref: hashes.reference(key, "", 0, false)}
		case *tg.Channel:
			key := peerKey{kind: peerKindChannel, id: chat.ID}
			peers[key] = dialogInfo{title: chat.Title, ref: hashes.reference(key, chat.Username, chat.AccessHash, chat.Min)}
		}
	}
	return peers
}

func (key peerKey) reference() string { return key.kind + ":" + strconv.FormatInt(key.id, 10) }

func (hashes peerHashes) reference(key peerKey, username string, hash int64, minimal bool) string {
	if username != "" {
		return "@" + username
	}
	if minimal || (key.kind != peerKindChat && hash == 0) {
		return ""
	}
	ref := key.reference()
	if hashes != nil {
		hashes[ref] = hash
	}
	return ref
}

func peerSetting(accountID, ref string) string { return "telegram.peer:" + accountID + ":" + ref }

//nolint:ireturn // gotd peer constructors share one interface.
func privatePeer(ctx context.Context, ref string, cfg []Config) (tg.InputPeerClass, error) {
	key, err := parsePeerKey(ref)
	if err != nil {
		return nil, err
	}
	hash, err := key.loadHash(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if key.kind == peerKindChat {
		return &tg.InputPeerChat{ChatID: key.id}, nil
	}
	if key.kind == peerKindUser {
		return &tg.InputPeerUser{UserID: key.id, AccessHash: hash}, nil
	}
	return &tg.InputPeerChannel{ChannelID: key.id, AccessHash: hash}, nil
}

func parsePeerKey(ref string) (peerKey, error) {
	kind, raw, _ := strings.Cut(ref, ":")
	id, err := strconv.ParseInt(raw, 10, 64)
	key := peerKey{kind: kind, id: id}
	if err != nil || id <= 0 || key.reference() != ref {
		return peerKey{}, errors.New("telegram: invalid peer ID")
	}
	switch kind {
	case peerKindChat, peerKindUser, peerKindChannel:
		return key, nil
	default:
		return peerKey{}, errors.New("telegram: invalid peer kind")
	}
}

func (key peerKey) loadHash(ctx context.Context, cfg []Config) (int64, error) {
	if len(cfg) != 1 || cfg[0].Store == nil || cfg[0].AccountID == "" {
		return 0, errors.New("telegram: peer requires an account")
	}
	value, err := cfg[0].Store.Setting(ctx, peerSetting(cfg[0].AccountID, key.reference()))
	if err != nil {
		return 0, fmt.Errorf("telegram: refresh dialogs to resolve peer: %w", err)
	}
	hash, err := strconv.ParseInt(value, 10, 64)
	if err != nil || (hash == 0 && key.kind != peerKindChat) {
		return 0, errors.New("telegram: invalid stored peer")
	}
	return hash, nil
}
