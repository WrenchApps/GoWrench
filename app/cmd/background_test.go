package main

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestLateShutdownResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		workerDone := make(chan struct{})
		close(workerDone)
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		release := make(chan struct{})
		started := false
		err := finishShutdown(ctx, workerDone, func(context.Context) error {
			started = true
			<-release
			return nil
		})
		// The caller has stopped receiving. synctest detects a blocked result sender.
		close(release)
		synctest.Wait()
		if !started || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("exporter started=%v shutdown=%v", started, err)
		}
	})
}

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
