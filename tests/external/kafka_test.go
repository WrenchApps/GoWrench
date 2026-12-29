//go:build external

package external_test

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
	"wrench/app/startup/connections"
)

func TestKafka(t *testing.T) {
	const addr = "kafka:9092"
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	conn, err := kafka.DialContext(ctx, "tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err = conn.CreateTopics(kafka.TopicConfig{Topic: "orders", NumPartitions: 1, ReplicationFactor: 1}); err != nil {
		t.Fatal(err)
	}
	h := serviceRouter(t, `connections:
  kafka: [{id: broker, bootstrapServers: "kafka:9092", connectionType: plaintext}]
api:
  endpoints: [{route: /orders, method: post, actionId: send}]
actions:
  - id: send
    type: kafkaProducer
    kafka:
      connectionId: broker
      topicName: orders
      messageKey: "{{id}}"
      headers: {source: fixture}`)
	const payload = `{"id":"A1"}`
	if got := post(t, h, "/orders", payload, 200); got != "" {
		t.Errorf("expected empty response, got %q", got)
	}
	reader := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{addr}, Topic: "orders", Partition: 0})
	defer reader.Close()
	msg, err := reader.ReadMessage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if string(msg.Key) != "A1" || string(msg.Value) != payload || len(msg.Headers) != 1 || msg.Headers[0].Key != "source" || string(msg.Headers[0].Value) != "fixture" {
		t.Fatalf("unexpected record: %+v", msg)
	}
	t.Run("Canceled", func(t *testing.T) {
		canceled, stop := context.WithCancel(ctx)
		stop()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequestWithContext(canceled, "POST", "/orders", strings.NewReader(payload)))
		if w.Code != 500 || w.Body.String() != "Kafka publish failed" || w.Header().Get("Content-Type") != "text/plain" {
			t.Fatalf("unexpected cancellation %d %q", w.Code, w.Body)
		}
	})
	t.Run("ClosedWriter", func(t *testing.T) {
		writer, err := connections.GetKafkaWrite("broker", "orders")
		if err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		if body := post(t, h, "/orders", payload, 500); body != "Kafka publish failed" {
			t.Fatal("expected an error after closing the Kafka writer")
		}
	})
}
