package connections

import (
	"context"
	"errors"
	"github.com/segmentio/kafka-go"
)

// Close is called once after HTTP drain. The caller bounds Kafka Close,
// which waits for outstanding writes and has no context parameter.
func Close(ctx context.Context) error {
	writersMu.Lock()
	writers := kafkaWriter
	kafkaWriter = make(map[writerKey]*kafka.Writer)
	writersMu.Unlock()
	var err error
	for _, conn := range natsConnections {
		err = errors.Join(err, conn.FlushWithContext(ctx))
		conn.Close()
	}
	for _, client := range redisClients {
		err = errors.Join(err, client.Close())
	}
	for _, writer := range writers {
		err = errors.Join(err, writer.Close())
	}
	return err
}
