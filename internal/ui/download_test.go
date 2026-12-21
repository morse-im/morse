package ui

import (
	"context"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type downloadChats struct{ ChatService }

func (downloadChats) Download(_ context.Context, account, peer string, id int, start func(string, int64) io.Writer) error {
	if account != "a" || peer != "me" || id != 5 {
		return context.Canceled
	}
	_, err := io.WriteString(start("..\\dir/файл\r\n.txt", 3), "abc")
	return err
}

func TestDownloadAttachment(t *testing.T) {
	reg := accountRegistry{cfg: Config{Accounts: []Account{{ID: "a"}}, Chats: downloadChats{}}}
	for _, tc := range []struct {
		body string
		code int
	}{
		{"account=a&peer=me&id=5", 200}, {"account=b&peer=me&id=5", 409}, {"account=a&peer=me&id=0", 400}, {"account=a&peer=me&id=2147483648", 400}, {"account=a&peer=me&id=6", 502},
	} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/chats/download", strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		reg.downloadMessage(w, r)
		if w.Code != tc.code {
			t.Errorf("%s: status %d", tc.body, w.Code)
		}
		if tc.code == 200 {
			kind, p, err := mime.ParseMediaType(w.Header().Get("Content-Disposition"))
			if err != nil || kind != "attachment" || p["filename"] != "файл.txt" || w.Body.String() != "abc" || w.Header().Get("Content-Length") != "3" || w.Header().Get("Content-Type") != "application/octet-stream" {
				t.Errorf("attachment %v %q", w.Header(), w.Body.String())
			}
		} else if w.Header().Get("Content-Disposition") != "" {
			t.Error("downloaded an error")
		}
	}
}
