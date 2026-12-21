package ui

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/morse-im/morse/internal/voice"
)

type voiceNoteSender interface {
	SendVoiceNote(ctx context.Context, account, peer string, note voice.Note) error
}

func (reg *accountRegistry) sendVoiceNote(w http.ResponseWriter, r *http.Request) {
	cfg := reg.snapshot()
	service, ok := cfg.Chats.(voiceNoteSender)
	if !ok {
		http.Error(w, "Voice notes unavailable", http.StatusServiceUnavailable)
		return
	}
	account := activeAccount(r, cfg.Accounts)
	posted, err := url.PathUnescape(r.Header.Get("X-Morse-Account"))
	if err != nil || account == "" || account != posted {
		http.Error(w, "Account changed. Reopen chats.", http.StatusConflict)
		return
	}
	peer, err := url.PathUnescape(r.Header.Get("X-Morse-Peer"))
	peer = strings.TrimSpace(peer)
	if err != nil || !validChatPeer(peer) {
		http.Error(w, "Invalid chat", http.StatusBadRequest)
		return
	}
	pcm := readVoicePCM(w, r)
	if pcm == nil {
		return
	}
	note, err := voice.EncodeVoiceNote(r.Context(), pcm)
	if err != nil {
		http.Error(w, "Voice encoding failed", http.StatusInternalServerError)
		return
	}
	err = service.SendVoiceNote(r.Context(), account, peer, note)
	if err != nil {
		http.Error(w, "Voice note send failed", http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func readVoicePCM(w http.ResponseWriter, r *http.Request) []byte {
	if r.ContentLength > voice.MaxPCMBytes {
		http.Error(w, "Voice note too long", http.StatusRequestEntityTooLarge)
		return nil
	}
	if r.Header.Get("Content-Type") != "application/octet-stream" || r.ContentLength <= 0 || r.ContentLength%2 != 0 {
		http.Error(w, "Invalid recording", http.StatusBadRequest)
		return nil
	}
	pcm, err := io.ReadAll(http.MaxBytesReader(w, r.Body, r.ContentLength))
	if err != nil || int64(len(pcm)) != r.ContentLength {
		http.Error(w, "Incomplete recording", http.StatusBadRequest)
		return nil
	}
	return pcm
}
