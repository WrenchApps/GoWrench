package connections

import (
	"github.com/segmentio/kafka-go"
	"testing"
)

func BenchmarkWriterLookup(b *testing.B) {
	old := kafkaWriter
	defer func() { kafkaWriter = old }()
	writer := new(kafka.Writer)
	kafkaWriter = map[writerKey]*kafka.Writer{{"events", "orders"}: writer}
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if got, err := GetKafkaWrite("events", "orders"); err != nil || got != writer {
				b.Error("writer cache miss")
				return
			}
		}
	})
}
