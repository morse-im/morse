// Command chat-smoke serves the chat UI with in-memory conversations until stdin closes.
package main

import (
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
)

const team = "@team"

type chats struct {
	mu       sync.Mutex
	rows     map[string][]ui.Message
	incoming chan ui.Message
}

func (c *chats) Dialogs(context.Context, string) ([]ui.Chat, error) {
	return []ui.Chat{{Peer: team, Title: "Team"}, {Peer: "@other", Title: "Other"}}, nil
}

func (c *chats) History(ctx context.Context, account, peer string, limit int) ([]ui.Message, error) {
	return c.HistoryBefore(ctx, account, peer, limit, 0)
}

func (c *chats) HistoryBefore(_ context.Context, _, peer string, limit, beforeID int) ([]ui.Message, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	rows := c.rows[peer]
	// IDs start at one and are contiguous. The cursor is exclusive.
	if beforeID > 0 {
		rows = rows[:min(len(rows), beforeID-1)]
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
			deliver(ctx, row)
			deliver(ctx, row) // Simulate replay after reconnect.
		}
	}
}

func (c *chats) add(peer, text string, outgoing bool) ui.Message {
	c.mu.Lock()
	defer c.mu.Unlock()
	row := ui.Message{ID: len(c.rows[peer]) + 1, Text: text, Out: outgoing, Date: "12:00"}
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
	mux.HandleFunc("POST /fixture/incoming", service.inject)
	mux.Handle("/", ui.NewWithConfig(ui.Config{
		Accounts: []ui.Account{{ID: "smoke", DisplayName: "Smoke"}}, Chats: service,
	}))
	server := httptest.NewServer(mux)
	defer server.Close()
	defer server.CloseClientConnections()
	fmt.Println(server.URL)
	_, _ = io.Copy(io.Discard, os.Stdin)
}
