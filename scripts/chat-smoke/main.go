// Command chat-smoke serves the chat UI with in-memory conversations until stdin closes.
package main

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/morse-im/morse/internal/ui"
	"github.com/morse-im/morse/internal/voice"
)

const team = "@team"

type fixtureReader struct{}

func (fixtureReader) Read(string) error { return nil }

func (fixtureReader) Stop() error { return nil }

func pinned() ui.Chat { return ui.Chat{Peer: team, Title: "Team"} }

type chats struct {
	notes    map[string]map[int][]byte
	edits    map[string]map[int][]ui.MessageEdit
	drafts   map[[2]string]ui.Draft
	mu       sync.Mutex
	next     map[string]int
	rows     map[string][]ui.Message
	incoming chan ui.Message
}

func (c *chats) LoadDraft(_ context.Context, account, peer string) (ui.Draft, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.drafts[[2]string{account, peer}], nil
}

func (c *chats) SaveDraft(_ context.Context, account, peer string, d ui.Draft) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.drafts == nil {
		c.drafts = make(map[[2]string]ui.Draft)
	}
	c.drafts[[2]string{account, peer}] = d
	return nil
}

func (c *chats) Dialogs(context.Context, string) ([]ui.Chat, error) {
	return []ui.Chat{pinned(), {Peer: "@other", Title: "Other", Cursor: "batch+2&"}}, nil
}

func (c *chats) MoreDialogs(_ context.Context, _, after string) ([]ui.Chat, error) {
	if after == "batch+2&" {
		rows := make([]ui.Chat, 2, 26)
		rows[0] = pinned()
		rows[1] = ui.Chat{Peer: "@remote", Title: "Remote team"}
		for id := range 24 {
			rows = append(rows, ui.Chat{Peer: fmt.Sprintf("@room%d", id), Title: fmt.Sprintf("Room %d", id)})
		}
		rows[len(rows)-1].Cursor = "last"
		return rows, nil
	}
	if after == "last" {
		return []ui.Chat{pinned(), {Peer: "@final", Title: "Final"}}, nil
	}
	return nil, fmt.Errorf("unexpected cursor %q", after)
}

func (c *chats) History(ctx context.Context, account, peer string, limit int) ([]ui.Message, error) {
	return c.HistoryBefore(ctx, account, peer, limit, 0)
}

func (c *chats) HistoryBefore(_ context.Context, _, peer string, limit, beforeID int) ([]ui.Message, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	rows := c.rows[peer]
	if beforeID > 0 {
		i, _ := slices.BinarySearchFunc(rows, beforeID, func(row ui.Message, id int) int { return cmp.Compare(row.ID, id) })
		rows = rows[:i]
	}
	return slices.Clone(rows[max(0, len(rows)-limit):]), nil
}

func (c *chats) Send(_ context.Context, _, peer, text string) error {
	c.add(peer, text, true)
	return nil
}

func (c *chats) Reply(ctx context.Context, account, peer, text string, _ int) error {
	return c.Send(ctx, account, peer, text)
}

func (c *chats) Watch(ctx context.Context, _, peer string, deliver func(context.Context, ui.Message)) error {
	if peer != team {
		<-ctx.Done()
		return nil
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case row := <-c.incoming:
			if row.ID == 0 {
				return nil
			}
			deliver(ctx, row)
			deliver(ctx, row) // Simulate replay after reconnect.
		}
	}
}

func (c *chats) SendVoiceNote(_ context.Context, _, peer string, note voice.Note) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.notes == nil {
		c.notes = make(map[string]map[int][]byte)
	}
	if c.notes[peer] == nil {
		c.notes[peer] = make(map[int][]byte)
	}
	c.next[peer]++
	id := c.next[peer]
	c.notes[peer][id] = note.Ogg
	c.rows[peer] = append(c.rows[peer], ui.Message{ID: id, Out: true, Voice: true, Downloadable: true, Attachment: "Voice note"})
	return nil
}

func (c *chats) Download(_ context.Context, _, peer string, id int, start func(string, int64) io.Writer) error {
	c.mu.Lock()
	data := c.notes[peer][id]
	c.mu.Unlock()
	if len(data) == 0 {
		return fmt.Errorf("unknown voice note %d", id)
	}
	_, err := start("note.ogg", int64(len(data))).Write(data)
	return err
}

func (c *chats) add(peer, text string, outgoing bool) ui.Message {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.next == nil {
		c.next = make(map[string]int)
	}
	c.next[peer]++
	row := ui.Message{ID: c.next[peer], Text: text, Out: outgoing, Date: "12:00"}
	c.rows[peer] = append(c.rows[peer], row)
	return row
}

func (c *chats) inject(w http.ResponseWriter, r *http.Request) {
	row := c.add(team, "Incoming update", false)
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	select {
	case c.incoming <- row:
		w.WriteHeader(http.StatusNoContent)
	case <-ctx.Done():
		http.Error(w, "no active Team stream", http.StatusGatewayTimeout)
	}
}

func main() {
	service := &chats{rows: make(map[string][]ui.Message), incoming: make(chan ui.Message)}
	for id := 1; id <= 123; id++ {
		service.add(team, fmt.Sprintf("Team message %d", id), false)
	}
	service.add("@other", "Other conversation", false)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /fixture/gap", func(w http.ResponseWriter, r *http.Request) {
		for range 113 {
			service.add(team, "While offline", false)
		}
		select {
		case service.incoming <- ui.Message{}:
			w.WriteHeader(http.StatusNoContent)
		case <-r.Context().Done():
			return
		}
	})
	mux.HandleFunc("POST /fixture/incoming", service.inject)
	mux.Handle("/", ui.NewWithConfig(ui.Config{
		Accounts: []ui.Account{{ID: "smoke", DisplayName: "Smoke"}}, Chats: service, Reader: fixtureReader{},
	}))
	server := httptest.NewServer(mux)
	defer server.Close()
	defer server.CloseClientConnections()
	fmt.Println(server.URL)
	_, _ = io.Copy(io.Discard, os.Stdin)
}
