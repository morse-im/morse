package main

import (
	"testing"

	"github.com/gotd/td/tg"
)

func TestPeerTitle(t *testing.T) {
	names := map[peerKey]string{
		{kind: "user", id: 1}:    "Alice",
		{kind: "chat", id: 2}:    "Team",
		{kind: "channel", id: 3}: "Channel",
	}
	tests := []struct {
		name string
		peer tg.PeerClass
		want string
	}{
		{name: "user", peer: &tg.PeerUser{UserID: 1}, want: "Alice"},
		{name: "chat", peer: &tg.PeerChat{ChatID: 2}, want: "Team"},
		{name: "channel", peer: &tg.PeerChannel{ChannelID: 3}, want: "Channel"},
		{name: "unknown", peer: &tg.PeerUser{UserID: 9}, want: ""},
		{name: "same id different namespace", peer: &tg.PeerChat{ChatID: 1}, want: ""},
		{name: "nil", peer: nil, want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := peerTitle(test.peer, names); got != test.want {
				t.Fatalf("peerTitle() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestUserTitle(t *testing.T) {
	const firstName = "Ada"
	tests := []struct {
		name string
		user *tg.User
		want string
	}{
		{name: "full name", user: &tg.User{FirstName: firstName, LastName: "Lovelace"}, want: "Ada Lovelace"},
		{name: "first name", user: &tg.User{FirstName: firstName}, want: "Ada"},
		{name: "username", user: &tg.User{Username: "ada"}, want: "@ada"},
		{name: "id fallback", user: &tg.User{ID: 42}, want: "User 42"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := userTitle(test.user); got != test.want {
				t.Fatalf("userTitle() = %q, want %q", got, test.want)
			}
		})
	}
}
