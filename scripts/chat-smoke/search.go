package main

import (
	"context"
	"slices"
	"strings"

	"github.com/morse-im/morse/internal/ui"
)

func (c *chats) Search(_ context.Context, _, peer, query string, limit, beforeID int) ([]ui.Message, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	query = strings.ToLower(query)
	var matches []ui.Message
	for _, row := range slices.Backward(c.rows[peer]) {
		if beforeID > 0 && row.ID >= beforeID {
			continue
		}
		if strings.Contains(strings.ToLower(row.Text), query) {
			matches = append(matches, row)
			if len(matches) == limit {
				break
			}
		}
	}
	return matches, nil
}
