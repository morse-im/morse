package main

import (
	"context"
	"errors"
	"slices"

	"github.com/morse-im/morse/internal/ui"
)

// Call with c.mu held. Deletions leave gaps in the message IDs.
func (c *chats) messageIndex(peer string, id int) (int, error) {
	index := slices.IndexFunc(c.rows[peer], func(row ui.Message) bool { return row.ID == id })
	if index < 0 {
		return 0, errors.New("unknown message")
	}
	return index, nil
}

func (c *chats) Edit(_ context.Context, _, peer string, id int, text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	index, err := c.messageIndex(peer, id)
	if err != nil {
		return err
	}
	c.rows[peer][index].Text = text
	return nil
}

func (c *chats) Delete(_ context.Context, _, peer string, id int, _ bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	index, err := c.messageIndex(peer, id)
	if err != nil {
		return err
	}
	c.rows[peer] = slices.Delete(c.rows[peer], index, index+1)
	return nil
}

func (c *chats) Forward(_ context.Context, _, peer string, id int, target string) error {
	c.mu.Lock()
	index, err := c.messageIndex(peer, id)
	if err != nil {
		c.mu.Unlock()
		return err
	}
	text := c.rows[peer][index].Text
	c.mu.Unlock()
	c.add(target, text, true)
	return nil
}

func (c *chats) React(_ context.Context, _, peer string, id int, _ string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, err := c.messageIndex(peer, id)
	return err
}
