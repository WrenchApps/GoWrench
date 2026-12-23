package handlers

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRenewIdempLock(t *testing.T) {
	offline := errors.New("offline")
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"lost ownership", nil}, {"redis unavailable", offline},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			calls := 0
			err := renewIdempLock(ctx, time.Millisecond, func(attempt context.Context) (bool, error) {
				calls++
				if _, ok := attempt.Deadline(); !ok {
					t.Error("missing deadline")
				}
				if calls == 1 {
					return true, nil
				}
				return false, tc.err
			})
			if err == nil || calls != 2 || tc.err != nil && !errors.Is(err, tc.err) {
				t.Fatalf("calls=%d error=%v", calls, err)
			}
		})
	}
}

func TestRenewalStopsWithAction(t *testing.T) {
	for _, name := range []string{"return", "panic", "cancel"} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			started, stopped := make(chan struct{}), make(chan struct{})
			extend := func(attempt context.Context) (bool, error) {
				close(started)
				<-attempt.Done()
				close(stopped)
				return false, attempt.Err()
			}
			defer func() {
				p := recover()
				if (name == "panic" && p != "upstream") || (name != "panic" && p != nil) {
					t.Errorf("unexpected panic %v", p)
				}
				select {
				case <-stopped:
				default:
					t.Error("renewal worker still running")
				}
			}()
			err := runWithRenewal(ctx, 50*time.Millisecond, extend, func() {
				select {
				case <-started:
				case <-ctx.Done():
					t.Fatal("renewal did not start")
				}
				switch name {
				case "panic":
					panic("upstream")
				case "cancel":
					cancel()
				}
			})
			if err != nil {
				t.Fatalf("normal shutdown: %v", err)
			}
		})
	}
}
