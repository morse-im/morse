package ui

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/morse-im/morse/internal/voice"
)

type voiceService struct {
	fakeChatService

	calls         int
	account, peer string
	note          voice.Note
	err           error
}

func (s *voiceService) SendVoiceNote(_ context.Context, account, peer string, note voice.Note) error {
	s.calls++
	s.account = account
	s.peer = peer
	s.note = note
	return s.err
}

func TestVoiceNotePost(t *testing.T) {
	for _, tc := range []struct {
		account, peer, csrf string
		size, status        int
		failure             error
	}{
		{testAccountID, testPeer, testToken, 2048, 204, nil},
		{testAccountID, testPeer, testToken, voice.MaxPCMBytes + 2, 413, nil},
		{"other", testPeer, testToken, 2048, 409, nil},
		{testAccountID, " ", testToken, 2048, 400, nil},
		{testAccountID, testPeer, invalidValue, 2048, 403, nil},
		{testAccountID, testPeer, testToken, 1, 400, nil},
		{testAccountID, testPeer, testToken, 2048, 502, context.Canceled},
	} {
		s := &voiceService{err: tc.failure}
		handler := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: testAccountID}}, Chats: s})
		r := loopbackRequest(http.MethodPost, "/chats/voice", bytes.NewReader(make([]byte, tc.size)))
		r.Header.Set("Content-Type", "application/octet-stream")
		r.Header.Set("X-Morse-Account", tc.account)
		r.Header.Set("X-Morse-Peer", tc.peer)
		r.Header.Set("X-Morse-Csrf", tc.csrf)
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: testToken})
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != tc.status || bytes.Contains(w.Body.Bytes(), []byte("context canceled")) {
			t.Fatalf("status %d want %d: %s", w.Code, tc.status, w.Body)
		}
		if tc.status == 204 || tc.status == 502 {
			if s.calls != 1 || s.account != testAccountID || s.peer != testPeer || s.note.Seconds != 1 || !bytes.HasPrefix(s.note.Ogg, []byte("OggS")) {
				t.Fatal("wrong voice note")
			}
		} else if s.calls != 0 {
			t.Fatal("sent invalid note")
		}
	}
}
