package connections

import (
	"crypto/tls"
	"errors"
	"strings"
	"sync"
	"time"
	"wrench/app/manifest/connection_settings"

	"github.com/segmentio/kafka-go"
)

type KafkaConnection struct {
	Id      string
	Brokers []string
	Dialer  *kafka.Dialer
}

var kafkaConnections map[string]*KafkaConnection

type writerKey struct{ connectionID, topic string }

var writersMu sync.RWMutex
var kafkaWriter = make(map[writerKey]*kafka.Writer)

func loadConnectionsKafka(kafkaSettings []*connection_settings.KafkaConnectionSettings) error {
	writersMu.Lock()
	defer writersMu.Unlock()

	if len(kafkaSettings) > 0 && kafkaConnections == nil {
		kafkaConnections = make(map[string]*KafkaConnection)
	}

	if len(kafkaSettings) > 0 {
		for _, setting := range kafkaSettings {
			var dialer *kafka.Dialer

			if setting.ConnectionType == connection_settings.KafkaConnectionSsl {
				dialer = &kafka.Dialer{
					Timeout:   10 * time.Second,
					DualStack: true,
					TLS:       &tls.Config{},
				}
			} else {
				dialer = &kafka.Dialer{
					Timeout:   10 * time.Second,
					DualStack: true,
				}
			}

			kafkaConnections[setting.Id] = &KafkaConnection{
				Id:      setting.Id,
				Brokers: strings.Split(setting.BootstrapServers, ","),
				Dialer:  dialer,
			}
		}
	}

	return nil
}

func GetKafkaConnection(kafkaConnectionId string) (*KafkaConnection, error) {
	writersMu.Lock()
	defer writersMu.Unlock()
	return kafkaConnection(kafkaConnectionId)
}

func kafkaConnection(kafkaConnectionId string) (*KafkaConnection, error) {
	if len(kafkaConnectionId) == 0 ||
		len(kafkaConnections) == 0 ||
		kafkaConnections[kafkaConnectionId] == nil {
		return nil, errors.New("kafka without connection")
	}

	return kafkaConnections[kafkaConnectionId], nil
}

func GetKafkaWrite(kafkaConnectionId string, topicName string) (*kafka.Writer, error) {

	kafkaWriterKey := writerKey{kafkaConnectionId, topicName}
	writersMu.RLock()
	writer := kafkaWriter[kafkaWriterKey]
	writersMu.RUnlock()
	if writer != nil {
		return writer, nil
	}

	writersMu.Lock()
	defer writersMu.Unlock()
	writer = kafkaWriter[kafkaWriterKey]
	if writer != nil {
		return writer, nil
	}

	conn, err := kafkaConnection(kafkaConnectionId)

	if err != nil {
		return nil, err
	}

	writer = kafka.NewWriter(kafka.WriterConfig{
		Brokers:  conn.Brokers,
		Topic:    topicName,
		Balancer: &kafka.LeastBytes{},
		Dialer:   conn.Dialer,
	})
	kafkaWriter[kafkaWriterKey] = writer
	return writer, nil
}
