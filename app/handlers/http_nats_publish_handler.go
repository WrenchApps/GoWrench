package handlers

import (
	"context"
	"time"
	"wrench/app"
	contexts "wrench/app/contexts"
	settings "wrench/app/manifest/action_settings"
	"wrench/app/startup/connections"

	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type NatsPublishHandler struct {
	ActionSettings *settings.ActionSettings
	Next           Handler
}

func (handler *NatsPublishHandler) Do(ctx context.Context, wrenchContext *contexts.WrenchContext, bodyContext *contexts.BodyContext) {

	if (!wrenchContext.HasError || handler.ActionSettings.RunEvenIfFlowHasError) &&
		!wrenchContext.HasCache &&
		!wrenchContext.Unauthorized {
		start := time.Now()

		ctx, span := wrenchContext.GetSpan(ctx, *handler.ActionSettings)
		defer span.End()

		settings := handler.ActionSettings

		natsConn := connections.GetNatsConnectionById(settings.Nats.ConnectionId)
		publishCtx := wrenchContext.OutboundContext(ctx, span)
		data, err := bodyContext.GetBody(settings)
		if err == nil {
			err = publishCtx.Err()
		}
		if err != nil {
			integrationError(wrenchContext, bodyContext, span, 500, "NATS publish failed", settings)
		} else {

			msg := &nats.Msg{
				Subject: settings.Nats.SubjectName,
				Data:    data,
				//Header:  nats.Header{},    // create mapper to add headers in message
			}

			if natsConn == nil {
				err = nats.ErrConnectionClosed
			} else if settings.Nats.IsStream {
				js := connections.GetJetStreamByConnectionId(settings.Nats.ConnectionId)
				if js == nil {
					err = nats.ErrConnectionClosed
				} else {
					// Keep JetStream's default acknowledgement timeout when adding cancellation.
					ackCtx, cancel := context.WithTimeout(publishCtx, 5*time.Second)
					_, err = js.PublishMsg(msg, nats.Context(ackCtx))
					cancel()
				}

			} else {
				err = natsConn.PublishMsg(msg)
			}

			if err != nil {
				integrationError(wrenchContext, bodyContext, span, 500, "NATS publish failed", settings)
			} else if settings.ShouldPreserveBody() {
				bodyContext.SetBodyPreserved(settings.Id, []byte(""))
			} else {
				bodyContext.HttpStatusCode = 204
				bodyContext.SetBody([]byte(""))
			}
		}

		duration := time.Since(start).Seconds() * 1000
		handler.metricRecord(ctx, duration, settings.Nats.ConnectionId, settings.Nats.SubjectName)
	}

	if handler.Next != nil {
		handler.Next.Do(ctx, wrenchContext, bodyContext)
	}
}

func (handler *NatsPublishHandler) metricRecord(ctx context.Context, duration float64, connectionId string, subjectName string) {
	app.NatsPublishDuration.Record(ctx, duration,
		metric.WithAttributes(
			attribute.String("gowrench_connections_id", connectionId),
			attribute.String("nats_publish_subject_name", subjectName),
			attribute.String("instance", app.GetInstanceID()),
		),
	)
}

func (handler *NatsPublishHandler) SetNext(next Handler) {
	handler.Next = next
}
