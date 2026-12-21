package telegram

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/gotd/td/tg"
)

const poolAccount = "pool-one"

func TestPoolDrain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		pool := &Pool{connect: func(ctx context.Context, cfg Config, c *connection) error {
			c.serve(ctx, nil, &tg.User{})
			if cfg.AccountID == poolAccount {
				<-release // Simulate a pending session write.
			}
			return ctx.Err()
		}}
		run := func(id string) error {
			return Run(t.Context(), Config{AccountID: id, Pool: pool}, func(context.Context, *tg.Client, *tg.User) error { return nil })
		}
		err := run(poolAccount)
		if err != nil {
			t.Fatal(err)
		}
		forgotten, repeated := false, false
		go func() { pool.Forget(poolAccount); forgotten = true }()
		synctest.Wait()
		go func() { pool.Forget(poolAccount); repeated = true }()
		otherReady, removedRejected := false, false
		go func() { otherReady = run("bob") == nil }()
		go func() { removedRejected = run(poolAccount) != nil }()
		synctest.Wait()
		if !otherReady || !removedRejected {
			t.Errorf("during Forget: other ready = %t, removed rejected = %t", otherReady, removedRejected)
		}
		closed, closedRejected := false, false
		go func() { pool.Close(); closed = true }()
		synctest.Wait()
		go func() { closedRejected = run("bob") != nil }()
		synctest.Wait()
		if !closedRejected {
			t.Error("Close did not promptly reject new work")
		}
		if forgotten || repeated || closed {
			t.Error("returned before the session writer finished")
		}
		close(release)
		synctest.Wait()
		if !forgotten || !repeated || !closed {
			t.Error("drain did not finish")
		}
	})
}

func TestSharedClient(t *testing.T) {
	var starts atomic.Int32
	pool := &Pool{connect: func(ctx context.Context, cfg Config, c *connection) error {
		starts.Add(1)
		c.serve(ctx, nil, &tg.User{FirstName: cfg.AccountID})
		return ctx.Err()
	}}
	defer pool.Close()
	for _, account := range []string{poolAccount, "bob", poolAccount} {
		ctx, cancel := context.WithCancel(t.Context())
		err := Run(ctx, Config{AccountID: account, Pool: pool}, func(_ context.Context, _ *tg.Client, user *tg.User) error {
			if user.FirstName != account {
				t.Fatal("wrong account")
			}
			return nil
		})
		cancel()
		if err != nil {
			t.Fatal(err)
		}
	}
	if starts.Load() != 2 {
		t.Errorf("connections = %d", starts.Load())
	}
	pool.Forget(poolAccount)
	err := Run(t.Context(), Config{AccountID: poolAccount, Pool: pool}, func(context.Context, *tg.Client, *tg.User) error { return nil })
	if err == nil {
		t.Fatal("removed account was reconnected")
	}
	pool.Restore(poolAccount)
	err = Run(t.Context(), Config{AccountID: poolAccount, Pool: pool}, func(context.Context, *tg.Client, *tg.User) error { return nil })
	if err != nil || starts.Load() != 3 {
		t.Fatalf("restored account: connections = %d, error = %v", starts.Load(), err)
	}
}

func TestSharedClientFailure(t *testing.T) {
	failure := errors.New("offline")
	pool := &Pool{connect: func(context.Context, Config, *connection) error { return failure }}
	defer pool.Close()
	err := Run(t.Context(), Config{AccountID: poolAccount, Pool: pool}, func(context.Context, *tg.Client, *tg.User) error { return nil })
	if !errors.Is(err, failure) {
		t.Fatalf("connect failure: %v", err)
	}
}

func TestSlowSubscriberDoesNotBlockDelivery(t *testing.T) {
	key := peerKey{kind: peerKindUser, id: 9}
	stalled := make(chan Message)
	active := make(chan Message, 1)
	other := make(chan Message, 1)
	c := connection{listeners: map[chan Message]peerKey{stalled: key, active: key, other: {kind: peerKindChannel, id: 9}}}
	err := c.publish(t.Context(), &tg.UpdateShort{Update: &tg.UpdateNewMessage{Message: &tg.Message{ID: 8, PeerID: &tg.PeerUser{UserID: 9}}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 1 || (<-active).ID != 8 || len(other) != 0 {
		t.Fatal("message sent to the wrong subscriber")
	}
	select {
	case _, ok := <-stalled:
		if ok {
			t.Fatal("blocked subscriber should reconnect")
		}
	default:
		t.Fatal("blocked subscriber still registered")
	}
}

func TestCloseStopsInflightOperation(t *testing.T) {
	pool := &Pool{connect: func(ctx context.Context, _ Config, c *connection) error {
		c.serve(ctx, nil, &tg.User{})
		return ctx.Err()
	}}
	started := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		result <- Run(t.Context(), Config{AccountID: poolAccount, Pool: pool}, func(ctx context.Context, _ *tg.Client, _ *tg.User) error {
			close(started)
			<-ctx.Done()
			return ctx.Err()
		})
	}()
	<-started
	pool.Close()
	err := <-result
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("active call returned %v", err)
	}
}
