package handlers

import (
	"context"
	"testing"
	"wrench/app"
	"wrench/app/contexts"
	"wrench/app/manifest/action_settings"
	"wrench/app/manifest/action_settings/nats_settings"
)

func TestPublishNATSUnavailable(t *testing.T) {
	old := app.NatsPublishDuration
	defer func() { app.NatsPublishDuration = old }()
	app.NatsPublishDuration, _ = app.Meter.Float64Histogram("nats.test")
	for _, stream := range []bool{false, true} {
		h := NatsPublishHandler{ActionSettings: &action_settings.ActionSettings{Nats: &nats_settings.NatsSettings{ConnectionId: "missing", IsStream: stream}}}
		w := contexts.WrenchContext{Tracer: app.Tracer}
		b := contexts.BodyContext{Headers: map[string]string{"X-Previous": "fixture"}}
		h.Do(context.Background(), &w, &b)
		if !w.HasError || b.HttpStatusCode != 500 || b.GetBodyString() != "NATS publish failed" || b.ContentType != "text/plain" || len(b.Headers) > 0 {
			t.Errorf("unexpected failure %+v", b)
		}
	}
}
