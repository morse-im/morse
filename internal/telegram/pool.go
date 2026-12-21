package telegram

import (
	"context"
	"errors"
	"sync"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
)

// Pool owns the desktop connections. The archive must outlive Close.
type Pool struct {
	mu      sync.Mutex
	clients map[string]*connection
	closed  bool
	connect func(context.Context, Config, *connection) error
}

type connection struct {
	removed   bool // Protected by Pool.mu until the writer finishes.
	cancel    context.CancelFunc
	ready     chan struct{}
	done      chan struct{}
	err       error
	onStop    func(func()) func() bool
	api       *tg.Client
	user      *tg.User
	mu        sync.Mutex
	stopping  bool
	work      sync.WaitGroup
	listeners map[chan Message]peerKey
}

// Close cancels all account operations and waits for the session writers.
func (p *Pool) Close() {
	p.mu.Lock()
	p.closed = true
	clients := make([]*connection, 0, len(p.clients))
	for _, c := range p.clients {
		if c != nil {
			clients = append(clients, c)
		}
	}
	p.mu.Unlock()
	for _, c := range clients {
		c.cancel()
	}
	for _, c := range clients {
		<-c.done
	}
}

// Forget blocks new work before the account session is removed.
func (p *Pool) Forget(id string) {
	p.mu.Lock()
	if p.clients == nil {
		p.clients = make(map[string]*connection)
	}
	c := p.clients[id]
	if c == nil {
		p.clients[id] = nil
		p.mu.Unlock()
		return
	}
	// Keep the writer visible to Close and concurrent Forget calls.
	c.removed = true
	p.mu.Unlock()
	c.cancel()
	<-c.done

	p.mu.Lock()
	if p.clients[id] == c {
		p.clients[id] = nil
	}
	p.mu.Unlock()
}

// Restore allows a retry after a failed archive transaction.
func (p *Pool) Restore(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.clients[id] == nil {
		delete(p.clients, id)
	}
}

func (p *Pool) acquire(parent context.Context, cfg Config) (*connection, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil, errors.New("telegram: client pool closed")
	}
	if p.clients == nil {
		p.clients = make(map[string]*connection)
	}
	if c, exists := p.clients[cfg.AccountID]; exists {
		if c == nil || c.removed {
			return nil, errors.New("telegram: account removed")
		}
		select {
		case <-c.done:
		default:
			return c, nil
		}
	}
	return p.startLocked(parent, cfg), nil
}

func (p *Pool) startLocked(parent context.Context, cfg Config) *connection {
	ctx, cancel := context.WithCancel(context.WithoutCancel(parent))
	c := &connection{cancel: cancel, ready: make(chan struct{}), done: make(chan struct{}), listeners: make(map[chan Message]peerKey)}
	p.clients[cfg.AccountID] = c
	connect := p.connect
	if connect == nil {
		connect = connectAccount
	}
	go func() {
		defer close(c.done)
		defer cancel()
		c.err = connect(ctx, cfg, c)
		if c.err == nil {
			c.err = context.Canceled
		}
	}()
	return c
}

func connectAccount(ctx context.Context, cfg Config, c *connection) error {
	if cfg.Store == nil {
		return errors.New("telegram: missing archive")
	}
	_, err := cfg.Store.LoadSession(ctx, cfg.AccountID)
	if err != nil {
		return err
	}
	client, err := newClient(cfg, telegram.UpdateHandlerFunc(c.publish))
	if err != nil {
		return err
	}
	return client.Run(ctx, func(ctx context.Context) error {
		self, err := client.Self(ctx)
		if err != nil {
			return err
		}
		c.serve(ctx, client.API(), self)
		return ctx.Err()
	})
}

func (c *connection) serve(ctx context.Context, api *tg.Client, user *tg.User) {
	c.api, c.user = api, user
	c.onStop = func(cancel func()) func() bool { return context.AfterFunc(ctx, cancel) }
	close(c.ready)
	<-ctx.Done()
	c.mu.Lock()
	c.stopping = true
	c.mu.Unlock()
	c.work.Wait()
}

func (c *connection) run(ctx context.Context, fn func(context.Context, *tg.Client, *tg.User) error) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
		return c.err
	case <-c.ready:
	}
	c.mu.Lock()
	if c.stopping {
		c.mu.Unlock()
		return context.Canceled
	}
	c.work.Add(1)
	c.mu.Unlock()
	defer c.work.Done()
	request, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := c.onStop(cancel)
	defer stop()
	return fn(request, c.api, c.user)
}

func (c *connection) publish(_ context.Context, update tg.UpdatesClass) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, row := range updateMessages(update) {
		key := dialogPeerKey(row.PeerID)
		for ch, peer := range c.listeners {
			if peer != key {
				continue
			}
			select {
			case ch <- Message{ID: row.ID, Media: mediaInfo(row.Media), Document: DownloadName(row), Out: row.Out, Text: row.Message, Date: messageDate(row.Date)}:
			default:
				// A stalled browser must not block updates for other conversations.
				delete(c.listeners, ch)
				close(ch)
			}
		}
	}
	return nil
}

func (c *connection) listen(ctx context.Context, key peerKey, deliver func(context.Context, Message)) error {
	ch := make(chan Message, 64)
	c.mu.Lock()
	c.listeners[ch] = key
	c.mu.Unlock()
	defer func() { c.mu.Lock(); delete(c.listeners, ch); c.mu.Unlock() }()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-ch:
			if !ok {
				return errors.New("telegram: slow stream")
			}
			deliver(ctx, msg)
		}
	}
}
