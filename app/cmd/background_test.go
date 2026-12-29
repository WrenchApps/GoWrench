package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestShutdownWorkers(t *testing.T) {
	done := make(chan struct{})
	close(done)
	var calls int
	failed := errors.New("fixture")
	stop := func(ctx context.Context) error { calls++; return failed }
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := finishShutdown(ctx, done, stop, nil, stop); !errors.Is(err, failed) || calls != 2 {
		t.Fatalf("shutdown=%v calls=%d", err, calls)
	}
	blocked := make(chan struct{})
	cancel()
	if err := finishShutdown(ctx, blocked); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected bounded shutdown, got %v", err)
	}
}
