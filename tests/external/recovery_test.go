//go:build external

package external_test

import (
	"context"
	"encoding/json"
	"github.com/nats-io/nats.go"
	"github.com/segmentio/kafka-go"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
	"wrench/app/startup/connections"
)

// recovery.ps1 restarts only the disposable dependencies, keeping this process alive.
func TestBrokerRecovery(t *testing.T) {
	if os.Getenv("GW_RESTART_TEST") != "1" {
		t.Skip("requires recovery.ps1")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	conn, err := kafka.DialContext(ctx, "tcp", "kafka:9092")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err = conn.CreateTopics(kafka.TopicConfig{Topic: "orders", NumPartitions: 1, ReplicationFactor: 1}); err != nil {
		t.Fatal(err)
	}
	started, release := make(chan struct{}), make(chan struct{})
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-release:
			w.WriteHeader(201)
		case <-ctx.Done():
			w.WriteHeader(504)
		}
	}))
	t.Cleanup(backend.Close)
	h := serviceRouter(t, `connections:
  redis: [{id: cache, addresses: ["redis:6379"], tls: false}]
  nats: [{id: events, serverAddress: "nats://nats:4222"}]
  kafka: [{id: broker, bootstrapServers: "kafka:9092", connectionType: plaintext}]
idemps:
  - {id: orders, redisConnectionId: cache, key: "{{id}}", ttlInSeconds: 60}
api:
  endpoints:
    - {route: /cached, method: post, idempId: orders, actionId: echo}
    - {route: /pending, method: post, idempId: orders, actionId: pending}
    - {route: /event, method: post, actionId: event}
    - {route: /record, method: post, actionId: record}
actions:
  - id: pending
    type: httpRequest
    http: {request: {method: post, url: "`+backend.URL+`"}}
  - id: echo
    type: httpRequestMock
    http: {mock: {statusCode: 200, mirrorBody: true}}
  - id: event
    type: natsPublish
    nats: {connectionId: events, subjectName: fixtures}
  - id: record
    type: kafkaProducer
    kafka: {connectionId: broker, topicName: orders, messageKey: "{{id}}"}`)
	offset := int64(0)
	for i, body := range []string{`{"id":"before"}`, `{"id":"after"}`} {
		if i == 1 {
			pending := make(chan int, 1)
			go func() {
				w := httptest.NewRecorder()
				h.ServeHTTP(w, httptest.NewRequest("POST", "/pending", strings.NewReader(`{"id":"pending"}`)))
				pending <- w.Code
			}()
			select {
			case <-started:
			case code := <-pending:
				t.Fatalf("pending request ended early: %d", code)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			t.Log("READY_FOR_RESTART")
			waitForSignal(t, ctx, "/tmp/offline")
			// Keep Redis offline for at least one renewal attempt.
			time.Sleep(8 * time.Second)
			const during = `{"id":"during"}`
			reading := make(chan struct{})
			request := func(path string) int {
				w := httptest.NewRecorder()
				req := httptest.NewRequest("POST", path, strings.NewReader(during))
				if path == "/record" {
					req.Body = &observedBody{ReadCloser: req.Body, reading: reading}
				}
				h.ServeHTTP(w, req)
				t.Logf("outage %s returned %d", path, w.Code)
				return w.Code
			}
			if got := request("/cached"); got != 409 {
				t.Errorf("Redis outage status %d", got)
			}
			if got := request("/event"); got != 204 {
				t.Errorf("NATS outage status %d", got)
			}
			kafkaStatus := make(chan int, 1)
			go func() { kafkaStatus <- request("/record") }()
			// Signal recovery only after GoWrench has begun reading the Kafka request.
			select {
			case <-reading:
			case <-ctx.Done():
				t.Fatal("Kafka request did not start")
			}
			t.Log("OUTAGE_REQUESTS_SENT")
			waitForSignal(t, ctx, "/tmp/restored")
			close(release)
			if code := <-pending; code != 201 {
				t.Errorf("renewal failure changed upstream status to %d", code)
			}
			cache, err := connections.GetRedisConnection("cache")
			if err != nil {
				t.Fatal(err)
			}
			if keys, err := cache.Keys(ctx, "fixture:/pending:*:data").Result(); err != nil || len(keys) != 0 {
				t.Errorf("unexpected receipt after failed renewal, count=%d err=%v", len(keys), err)
			}
			if got := <-kafkaStatus; got != 200 {
				t.Errorf("Kafka outage status %d", got)
			}
			// The isolated NATS server restarted with zero counters. Check admission before the next publish.
			monitor := http.Client{Timeout: 3 * time.Second}
			res, err := monitor.Get("http://nats:8222/varz")
			if err != nil {
				t.Fatal(err)
			}
			var stats struct {
				Received int `json:"in_msgs"`
			}
			err = json.NewDecoder(res.Body).Decode(&stats)
			res.Body.Close()
			if err != nil || stats.Received != 1 {
				t.Errorf("NATS received %d after restart, err %v", stats.Received, err)
			}
		}
		t.Run([]string{"before", "after"}[i], func(t *testing.T) {
			t.Run("Redis", func(t *testing.T) {
				if got := post(t, h, "/cached", body, 200); got != body {
					t.Fatalf("got %s", got)
				}
				client, err := connections.GetRedisConnection("cache")
				if err != nil {
					t.Fatal(err)
				}
				keys, err := client.Keys(ctx, "fixture:/cached:*:data").Result()
				if err != nil || len(keys) == 0 {
					t.Fatalf("cache %v %v", keys, err)
				}
			})
			t.Run("NATS", func(t *testing.T) {
				observer, err := nats.Connect("nats://nats:4222")
				if err != nil {
					t.Fatal(err)
				}
				defer observer.Close()
				sub, err := observer.SubscribeSync("fixtures")
				if err != nil {
					t.Fatal(err)
				}
				if err = observer.FlushTimeout(3 * time.Second); err != nil {
					t.Fatal(err)
				}
				post(t, h, "/event", body, 204)
				msg, err := sub.NextMsg(5 * time.Second)
				if err != nil || string(msg.Data) != body {
					t.Fatalf("delivery %v %v", msg, err)
				}
			})
			t.Run("Kafka", func(t *testing.T) {
				post(t, h, "/record", body, 200)
				reader := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{"kafka:9092"}, Topic: "orders", Partition: 0})
				defer reader.Close()
				if err := reader.SetOffset(offset); err != nil {
					t.Fatal(err)
				}
				readCtx, stop := context.WithTimeout(ctx, 10*time.Second)
				defer stop()
				if i == 1 {
					queued, err := reader.ReadMessage(readCtx)
					if err != nil || string(queued.Value) != `{"id":"during"}` {
						t.Fatalf("outage delivery %s %v", queued.Value, err)
					}
				}
				msg, err := reader.ReadMessage(readCtx)
				offset = msg.Offset + 1
				if err != nil || string(msg.Value) != body {
					t.Fatalf("delivery %s %v", msg.Value, err)
				}
			})
		})
	}
}

type observedBody struct {
	io.ReadCloser
	reading chan struct{}
	once    sync.Once
}

func (b *observedBody) Read(buf []byte) (int, error) {
	b.once.Do(func() { close(b.reading) })
	return b.ReadCloser.Read(buf)
}

func waitForSignal(t *testing.T, ctx context.Context, file string) {
	t.Helper()
	for {
		if _, err := os.Stat(file); err == nil {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(200 * time.Millisecond):
		}
	}
}
