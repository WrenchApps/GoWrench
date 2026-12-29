package integration_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"wrench/app"
)

func TestPublishSNSCancellation(t *testing.T) {
	started, stopped := make(chan struct{}), make(chan struct{})
	dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		close(started)
		select {
		case <-r.Context().Done():
			close(stopped)
		case <-time.After(4 * time.Second):
		}
	}))
	defer dest.Close()
	t.Setenv("AWS_ENDPOINT_URL_SNS", dest.URL)
	t.Setenv("AWS_REGION", "us-east-1")
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	old := app.SnsPublishDuration
	defer func() { app.SnsPublishDuration = old }()
	app.SnsPublishDuration, _ = app.Meter.Float64Histogram("sns.test")
	cfg := install(t, parse(t, `service: {name: publish, version: "1"}
api:
  endpoints: [{route: /publish, method: post, actionId: send}]
actions:
  - id: send
    type: snsPublish
    sns: {topicArn: "arn:aws:sns:us-east-1:000000000000:fixture"}`))
	h := router(t, cfg)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, "POST", "/publish", strings.NewReader("fixture"))
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { defer close(done); h.ServeHTTP(w, req) }()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("SNS request did not start")
	}
	cancel()
	for _, wait := range []chan struct{}{done, stopped} {
		select {
		case <-wait:
		case <-time.After(2 * time.Second):
			t.Fatal("SNS cancellation did not finish")
		}
	}
	if w.Code != 500 || w.Body.String() != "SNS publish failed" || w.Header().Get("Content-Type") != "text/plain" {
		t.Fatalf("unexpected reply %d %q", w.Code, w.Body)
	}
}
