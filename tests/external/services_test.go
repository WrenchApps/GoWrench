//go:build external

package external_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"wrench/app"
	"wrench/app/cross_validation"
	settings "wrench/app/manifest/application_settings"
	"wrench/app/startup"
	"wrench/app/startup/connections"
)

// This package runs in its own process with disposable services.
func TestServices(t *testing.T) {
	var calls atomic.Int32
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(201)
		fmt.Fprintf(w, "order-%d", calls.Add(1))
	}))
	defer backend.Close()
	observer, err := nats.Connect("nats://nats:4222", nats.Timeout(3*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer observer.Close()
	subject := nats.NewInbox()
	sub, err := observer.SubscribeSync(subject)
	if err != nil {
		t.Fatal(err)
	}
	if err = observer.FlushTimeout(3 * time.Second); err != nil {
		t.Fatal(err)
	}
	cfg, err := settings.ParseToApplicationSetting([]byte(`
service: {name: test, version: "1"}
connections:
  redis:
    - {id: cache, addresses: ["redis:6379"], tls: false}
  nats:
    - {id: events, serverAddress: "nats://nats:4222"}
idemps:
  - id: orders
    redisConnectionId: cache
    key: "{{wrenchContext.request.headers.X-Order}}"
    ttlInSeconds: 60
rateLimits:
  - id: once
    redisConnectionId: cache
    routeEnabled: true
    requestsPerSecond: -1
    requestsPerMinute: 1
    burstLimit: 1
api:
  endpoints:
    - {route: /orders, method: post, idempId: orders, actionId: create}
    - {route: /limited, method: get, rateLimitId: once, actionId: ok}
    - {route: /publish, method: post, actionId: send}
actions:
  - id: create
    type: httpRequest
    http:
      request: {method: post, url: "` + backend.URL + `"}
  - id: ok
    type: httpRequestMock
    http:
      mock: {statusCode: 200, body: "ok", contentType: text/plain}
  - id: send
    type: natsPublish
    nats: {connectionId: events, subjectName: "` + subject + `"}
`))
	if err != nil {
		t.Fatal(err)
	}
	settings.ApplicationSettingsStatic = cfg
	result := cfg.Valid()
	result.Append(cross_validation.Valid())
	if result.HasError() {
		t.Fatal(result.GetErrors())
	}
	app.InitMetrics()
	ctx := context.Background()
	connections.LoadConnections(ctx)
	if len(connections.ErrorLoadConnections) > 0 {
		t.Fatal(connections.ErrorLoadConnections)
	}
	h := startup.LoadApplicationSettings(ctx, cfg)
	t.Run("Idempotency", func(t *testing.T) {
		for _, tc := range []struct {
			key   string
			count int32
		}{{"a", 1}, {"a", 1}, {"b", 2}} {
			r := httptest.NewRequest("POST", "/orders", nil)
			r.Header.Set("X-Order", tc.key)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 201 || w.Body.String() != fmt.Sprintf("order-%d", tc.count) || calls.Load() != tc.count {
				t.Fatalf("key %s: status=%d body=%s calls=%d, want 201 order-%d and %d calls", tc.key, w.Code, w.Body, calls.Load(), tc.count, tc.count)
			}
		}
	})
	t.Run("Redis", func(t *testing.T) {
		for _, want := range []int{200, 429} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/limited", nil))
			if w.Code != want {
				t.Fatalf("got %d %s, want %d", w.Code, w.Body, want)
			}
			if want == 429 && w.Header().Get("Retry-After") == "" {
				t.Error("missing Retry-After")
			}
		}
	})
	t.Run("NATS", func(t *testing.T) {
		const body = `{"event":"created"}`
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/publish", strings.NewReader(body)))
		if w.Code != 204 || w.Body.Len() != 0 {
			t.Fatalf("expected empty 204, got %d %s", w.Code, w.Body)
		}
		msg, err := sub.NextMsg(4 * time.Second)
		if err != nil {
			t.Fatal(err)
		}
		if string(msg.Data) != body {
			t.Errorf("payload = %s, want %s", msg.Data, body)
		}
	})
}
