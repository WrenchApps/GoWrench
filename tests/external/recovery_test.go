//go:build external

package external_test

import (
	"context"
	"github.com/nats-io/nats.go"
	"github.com/segmentio/kafka-go"
	"os"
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
	h := serviceRouter(t, `connections:
  redis: [{id: cache, addresses: ["redis:6379"], tls: false}]
  nats: [{id: events, serverAddress: "nats://nats:4222"}]
  kafka: [{id: broker, bootstrapServers: "kafka:9092", connectionType: plaintext}]
idemps:
  - {id: orders, redisConnectionId: cache, key: "{{id}}", ttlInSeconds: 60}
api:
  endpoints:
    - {route: /cached, method: post, idempId: orders, actionId: echo}
    - {route: /event, method: post, actionId: event}
    - {route: /record, method: post, actionId: record}
actions:
  - id: echo
    type: httpRequestMock
    http: {mock: {statusCode: 200, mirrorBody: true}}
  - id: event
    type: natsPublish
    nats: {connectionId: events, subjectName: fixtures}
  - id: record
    type: kafkaProducer
    kafka: {connectionId: broker, topicName: orders, messageKey: "{{id}}"}`)
	for i, body := range []string{`{"id":"before"}`, `{"id":"after"}`} {
		if i == 1 {
			t.Log("READY_FOR_RESTART")
			for {
				if _, err := os.Stat("/tmp/restored"); err == nil {
					break
				}
				select {
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				case <-time.After(200 * time.Millisecond):
				}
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
				if err := reader.SetOffset(int64(i)); err != nil {
					t.Fatal(err)
				}
				readCtx, stop := context.WithTimeout(ctx, 10*time.Second)
				defer stop()
				msg, err := reader.ReadMessage(readCtx)
				if err != nil || string(msg.Value) != body {
					t.Fatalf("delivery %s %v", msg.Value, err)
				}
			})
		})
	}
}
