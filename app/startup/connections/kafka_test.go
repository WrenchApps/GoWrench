package connections

import (
	"context"
	"github.com/segmentio/kafka-go"
	"sync"
	"testing"
	"time"
)

func TestConcurrentWriters(t *testing.T) {
	old := kafkaConnections
	defer func() { kafkaConnections = old }()
	kafkaConnections = make(map[string]*KafkaConnection)
	for _, id := range []string{"a", "a__b"} {
		kafkaConnections[id] = &KafkaConnection{Id: id, Brokers: []string{"127.0.0.1:1"}}
	}
	var results [64]*kafka.Writer
	var wg sync.WaitGroup
	for i := range results {
		wg.Go(func() {
			w, err := GetKafkaWrite("a", "b__c")
			if err != nil {
				t.Error(err)
			}
			results[i] = w
		})
	}
	wg.Wait()
	for _, w := range results {
		if w == nil || w != results[0] {
			t.Fatal("writer not reused")
		}
	}
	other, err := GetKafkaWrite("a__b", "c")
	if err != nil || other == results[0] {
		t.Fatal("writer key collision")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := Close(ctx); err != nil || len(kafkaWriter) != 0 {
		t.Fatalf("shutdown: %v", err)
	}
}
