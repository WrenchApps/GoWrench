//go:build external

package external_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/redis/go-redis/v9"
	"wrench/app"
	"wrench/app/cross_validation"
	settings "wrench/app/manifest/application_settings"
	"wrench/app/startup"
	"wrench/app/startup/connections"
)

// This package runs in its own process with disposable services.
func TestServices(t *testing.T) {
	var calls, retries atomic.Int32
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/retry" && retries.Add(1) == 1 {
			w.WriteHeader(503)
			return
		}
		// Keep the first concurrent request in flight while peers reach Redis.
		if r.URL.Path == "/concurrent" {
			time.Sleep(100 * time.Millisecond)
		}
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
  - id: scoped
    redisConnectionId: cache
    scope: "{{wrenchContext.request.headers.X-Tenant}}"
    key: "{{wrenchContext.request.headers.X-Order}}"
    ttlInSeconds: 60
  - id: orders
    redisConnectionId: cache
    key: "{{wrenchContext.request.headers.X-Order}}"
    ttlInSeconds: 60
  - {id: short, redisConnectionId: cache, key: "{{wrenchContext.request.headers.X-Order}}", ttlInSeconds: 60}
rateLimits:
  - id: once
    redisConnectionId: cache
    routeEnabled: true
    requestsPerSecond: -1
    requestsPerMinute: 1
    burstLimit: 1
api:
  endpoints:
    - {route: /scoped, method: post, idempId: scoped, actionId: recover}
    - {route: /retry, method: post, idempId: orders, actionId: retry}
    - {route: /short, method: post, idempId: short, actionId: create}
    - {route: /orders, method: post, idempId: orders, actionId: create}
    - {route: /recover-limit, method: post, rateLimitId: once, actionId: recover}
    - {route: /flow-limit, method: post, rateLimitId: once, idempId: orders, flowActionId: [ok, recover]}
    - {route: /recover-orders, method: post, idempId: orders, actionId: recover}
    - {route: /concurrent, method: post, idempId: orders, actionId: slow}
    - {route: /limited, method: get, rateLimitId: once, actionId: ok}
    - {route: /publish, method: post, actionId: send}
    - {route: /stream, method: post, actionId: stream}
actions:
  - id: slow
    type: httpRequest
    http:
      request: {method: post, url: "` + backend.URL + `/concurrent"}
  - id: retry
    type: httpRequest
    http:
      request: {method: post, url: "` + backend.URL + `/retry"}
  - id: create
    type: httpRequest
    http:
      request: {method: post, url: "` + backend.URL + `"}
  - id: recover
    type: httpRequest
    runEvenIfFlowHasError: true
    http:
      request: {method: post, url: "` + backend.URL + `"}
  - id: ok
    type: httpRequestMock
    http:
      mock: {statusCode: 200, body: "ok", contentType: text/plain}
  - id: stream
    type: natsPublish
    nats: {connectionId: events, subjectName: "` + subject + `.stream", isStream: true}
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
	t.Run("FailedReplacement", func(t *testing.T) {
		broker, cache := cfg.Connections.Nats[0], cfg.Connections.Redis[0]
		address, addresses := broker.ServerAddress, cache.Addresses
		previousErrors := connections.ErrorLoadConnections
		defer func() {
			broker.ServerAddress, cache.Addresses = address, addresses
			connections.ErrorLoadConnections = previousErrors
		}()
		broker.ServerAddress = "nats://127.0.0.1:1"
		cache.Addresses = []string{"127.0.0.1:1"}
		connections.LoadConnections(ctx)
		if len(connections.ErrorLoadConnections) != 2 {
			t.Fatal("expected both replacements to fail")
		}
		if err := connections.GetNatsConnectionById("events").FlushTimeout(time.Second); err != nil {
			t.Fatal(err)
		}
		client, err := connections.GetRedisConnection("cache")
		if err != nil {
			t.Fatal(err)
		}
		if err := client.Ping(ctx).Err(); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("ReplacedClients", func(t *testing.T) {
		oldNATS := connections.GetNatsConnectionById("events")
		oldRedis, err := connections.GetRedisConnection("cache")
		if err != nil {
			t.Fatal(err)
		}
		connections.LoadConnections(ctx)
		if len(connections.ErrorLoadConnections) != 0 {
			t.Fatal(connections.ErrorLoadConnections)
		}
		if !oldNATS.IsClosed() {
			t.Error("replaced NATS client still open")
		}
		if err := oldRedis.Ping(ctx).Err(); !errors.Is(err, redis.ErrClosed) {
			t.Errorf("replaced Redis client ping = %v, want closed", err)
		}
	})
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
	t.Run("ConcurrentIdempotency", func(t *testing.T) {
		before := calls.Load()
		check := func(key string, want int32) {
			req := httptest.NewRequest("POST", "/concurrent", nil)
			req.Header.Set("X-Order", key)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != 201 || w.Body.String() != fmt.Sprintf("order-%d", want) {
				t.Errorf("key %s: got %d %s, want 201 order-%d", key, w.Code, w.Body, want)
			}
		}
		var ready, done sync.WaitGroup
		start := make(chan struct{})
		ready.Add(4)
		done.Add(4)
		for range 4 {
			go func() {
				defer done.Done()
				ready.Done()
				<-start
				check("shared", before+1)
			}()
		}
		ready.Wait()
		close(start)
		done.Wait()
		if calls.Load() != before+1 {
			t.Fatalf("same key caused %d backend calls", calls.Load()-before)
		}
		check("other", before+2)
		if calls.Load() != before+2 {
			t.Fatalf("expected two calls, got %d", calls.Load()-before)
		}
	})
	t.Run("IdempotencyWithRecovery", func(t *testing.T) {
		before := calls.Load()
		for i := 0; i < 2; i++ {
			r := httptest.NewRequest("POST", "/recover-orders", nil)
			r.Header.Set("X-Order", "recovery")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 201 || calls.Load()-before != 1 {
				t.Fatalf("status=%d calls=%d", w.Code, calls.Load()-before)
			}
		}
	})
	t.Run("RateLimitWithRecovery", func(t *testing.T) {
		for _, path := range []string{"/recover-limit", "/flow-limit"} {
			t.Run(strings.TrimPrefix(path, "/"), func(t *testing.T) {
				before := calls.Load()
				for i, key := range []string{"first", "first", "other"} {
					req := httptest.NewRequest("POST", path, strings.NewReader("{}"))
					req.Header.Set("X-Order", key)
					w := httptest.NewRecorder()
					h.ServeHTTP(w, req)
					if calls.Load() != before+1 {
						t.Fatalf("attempt %d: got %d upstream calls, want 1", i+1, calls.Load()-before)
					}
					if i == 0 {
						if w.Code != 201 {
							t.Fatalf("first call: %d %s", w.Code, w.Body)
						}
						continue
					}
					retry, err := strconv.Atoi(w.Header().Get("Retry-After"))
					if err != nil || retry < 0 || retry > 60 || w.Code != 429 || w.Header().Get("Content-Type") != "text/plain" || w.Body.String() != "rate limit exceeded" {
						t.Errorf("attempt %d: %d %v %q", i+1, w.Code, w.Header(), w.Body.String())
					}
				}
			})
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
	t.Run("CanceledJetStreamAck", func(t *testing.T) {
		// Receive the message but withhold the acknowledgement until the caller cancels.
		pending, err := observer.SubscribeSync(subject + ".stream")
		if err != nil {
			t.Fatal(err)
		}
		defer pending.Unsubscribe()
		if err := observer.FlushTimeout(3 * time.Second); err != nil {
			t.Fatal(err)
		}
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		w := httptest.NewRecorder()
		r := httptest.NewRequestWithContext(ctx, "POST", "/stream", strings.NewReader("{}"))
		done := make(chan struct{})
		go func() { defer close(done); h.ServeHTTP(w, r) }()
		if _, err := pending.NextMsg(3 * time.Second); err != nil {
			t.Fatal(err)
		}
		stop()
		select {
		case <-done:
			if w.Code != 500 {
				t.Fatalf("canceled acknowledgement returned %d", w.Code)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("publish kept waiting for acknowledgement after cancellation")
		}
	})
	t.Run("CanceledNATS", func(t *testing.T) {
		ctx, stop := context.WithCancel(t.Context())
		stop()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequestWithContext(ctx, "POST", "/publish", strings.NewReader(`{"event":"canceled"}`)))
		if w.Code != 500 {
			t.Fatalf("canceled publish returned %d", w.Code)
		}
		if _, err := sub.NextMsg(250 * time.Millisecond); err != nats.ErrTimeout {
			t.Fatalf("unexpected delivery or error: %v", err)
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
	order := func(t *testing.T, path, tenant, key string, status int) string {
		t.Helper()
		r := httptest.NewRequest("POST", path, strings.NewReader(tenant))
		r.Header.Set("X-Tenant", tenant)
		if key != "" {
			r.Header.Set("X-Order", key)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s got %d %s want %d", path, w.Code, w.Body, status)
		}
		return w.Body.String()
	}
	t.Run("RetryAfterFailure", func(t *testing.T) {
		order(t, "/retry", "a", "retry", 503)
		order(t, "/retry", "a", "retry", 201)
		order(t, "/retry", "a", "retry", 201)
		if retries.Load() != 2 {
			t.Fatalf("attempts %d", retries.Load())
		}
	})
	t.Run("Expiration", func(t *testing.T) {
		a := order(t, "/short", "a", "ttl", 201)
		if order(t, "/short", "a", "ttl", 201) != a {
			t.Fatal("missing cache hit")
		}
		client, err := connections.GetRedisConnection("cache")
		if err != nil {
			t.Fatal(err)
		}
		keys, err := client.Keys(ctx, "test:/short:*:data").Result()
		if err != nil || len(keys) != 1 {
			t.Fatalf("keys %v err %v", keys, err)
		}
		ttl, err := client.TTL(ctx, keys[0]).Result()
		if err != nil || ttl < 55*time.Second || ttl > 60*time.Second {
			t.Fatalf("ttl %v err %v", ttl, err)
		}
		if err := client.Expire(ctx, keys[0], time.Second).Err(); err != nil {
			t.Fatal(err)
		}
		time.Sleep(1200 * time.Millisecond)
		if order(t, "/short", "a", "ttl", 201) == a {
			t.Fatal("stale cache hit")
		}
	})
	t.Run("ConsumerKeys", func(t *testing.T) {
		for _, key := range []string{"", "shared"} {
			before := calls.Load()
			a := order(t, "/orders", "a", key, 201)
			b := order(t, "/orders", "b", key, 201)
			if a != b || calls.Load() != before+1 {
				t.Errorf("expected shared result for key %q, got %q and %q", key, a, b)
			}
		}
		a := order(t, "/orders", "a", "a:42", 201)
		b := order(t, "/orders", "b", "b:42", 201)
		if a == b || order(t, "/orders", "a", "a:42", 201) != a {
			t.Fatal("tenant-prefixed keys must isolate results")
		}
	})
	t.Run("ScopedConsumerKeys", func(t *testing.T) {
		before := calls.Load()
		for _, pair := range [][2]string{{"a", "shared"}, {"b", "shared"}, {"a:b", "c"}, {"a", "b:c"}} {
			got := order(t, "/scoped", pair[0], pair[1], 201)
			before++
			if got != fmt.Sprintf("order-%d", before) || order(t, "/scoped", pair[0], pair[1], 201) != got || calls.Load() != before {
				t.Fatalf("unexpected receipt %q for %v", got, pair)
			}
		}
	})
	t.Run("MissingScopeOrKey", func(t *testing.T) {
		before := calls.Load()
		req := httptest.NewRequest("POST", "/scoped", nil)
		req.Header.Add("X-Tenant", "a")
		req.Header.Add("X-Tenant", "b")
		req.Header.Set("X-Order", "shared")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 400 || w.Header().Get("Content-Type") != "text/plain" {
			t.Fatal(w.Code, w.Body.String())
		}
		for _, pair := range [][2]string{{"", "shared"}, {"a", ""}, {" ", "shared"}, {"a", " "}} {
			if got := order(t, "/scoped", pair[0], pair[1], 400); got != "Missing idempotency scope or key" {
				t.Error(got)
			}
		}
		if calls.Load() != before {
			t.Fatal("recovery action ran on an invalid request")
		}
	})
	// Close the application's client only after the scenarios that require it.
	t.Run("RedisClientClosed", func(t *testing.T) {
		client, err := connections.GetRedisConnection("cache")
		if err != nil {
			t.Fatal(err)
		}
		if err := client.Close(); err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/limited", nil))
		if w.Code != 500 || w.Body.String() == "ok" || w.Header().Get("Content-Type") != "text/plain" {
			t.Fatalf("closed Redis client returned %d %q", w.Code, w.Body)
		}
	})
}
