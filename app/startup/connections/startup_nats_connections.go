package connections

import (
	"fmt"
	"wrench/app"
	"wrench/app/manifest/action_settings"
	"wrench/app/manifest/connection_settings"

	"github.com/nats-io/nats.go"
)

var natsConnections map[string]*nats.Conn
var jetStreams map[string]nats.JetStreamContext

func GetNatsConnectionById(natsConnectionId string) *nats.Conn {
	if len(natsConnectionId) == 0 || natsConnections == nil {
		return nil
	}

	return natsConnections[natsConnectionId]
}

func GetJetStreamByConnectionId(natsConnectionId string) nats.JetStreamContext {
	if len(natsConnectionId) == 0 || natsConnections == nil {
		return nil
	}

	return jetStreams[natsConnectionId]
}

func loadConnectionNats(connNatsSetting []*connection_settings.NatsConnectionSettings) error {
	if len(connNatsSetting) > 0 {
		if natsConnections == nil {
			natsConnections = make(map[string]*nats.Conn)
		}

		for _, conn := range connNatsSetting {
			nc, err := nats.Connect(conn.ServerAddress)

			if err != nil {
				app.LogError2(fmt.Sprintf("Error nats connection: %v", err), err)
				return err
			}

			if previous := natsConnections[conn.Id]; previous != nil {
				// JetStream holds the old connection. loadJetStreams binds the replacement.
				delete(jetStreams, conn.Id)
				previous.Close()
			}
			natsConnections[conn.Id] = nc
		}
	}

	return nil
}

func loadJetStreams(settings []*action_settings.ActionSettings) error {
	var err error
	if len(settings) > 0 {
		for _, setting := range settings {
			if setting.Type == action_settings.ActionTypeNatsPublish {
				if setting.Nats.IsStream {
					if jetStreams == nil {
						jetStreams = make(map[string]nats.JetStreamContext)
					}

					if jetStreams[setting.Nats.ConnectionId] != nil {
						continue
					}

					conn := GetNatsConnectionById(setting.Nats.ConnectionId)
					if conn == nil {
						return fmt.Errorf("NATS connection unavailable for JetStream")
					}
					js, err := conn.JetStream()

					if err != nil {
						app.LogError2(fmt.Sprintf("Error nats jetstream: %v", err), err)
						return err
					}

					jetStreams[setting.Nats.ConnectionId] = js
				}
			}
		}
	}

	return err
}
