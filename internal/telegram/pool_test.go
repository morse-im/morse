package telegram

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/gotd/td/tg"
)

const poolAccount = "pool-one"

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
