package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestJWKSFetchCancellation(t *testing.T) {
	if refreshInterval(0) != 5*time.Minute {
		t.Fatal("unexpected default refresh interval")
	}
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	defer server.Close()
	cache := &jwksCache{url: server.URL}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := cache.lookup(ctx, nil, time.Minute); done <- err }()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("fetch did not start")
	}
	waitCtx, stop := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer stop()
	if _, err := cache.lookup(waitCtx, nil, time.Minute); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("waiting request: %v", err)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("fetch: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("issuer request was not canceled")
	}
	if cache.loading != nil || !cache.retryAfter.IsZero() {
		t.Fatal("canceled fetch blocked a future attempt")
	}
}
