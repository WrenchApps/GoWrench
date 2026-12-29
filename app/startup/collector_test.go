package startup

import (
	"testing"
	"wrench/app/manifest/otel_settings"
)

func TestCollectorEndpoint(t *testing.T) {
	for _, raw := range []string{"otel.example:4318", "http://otel.example:4318", "https://otel.example:4318/"} {
		s := &otel_settings.OtelSettings{Enable: true, CollectorUrl: raw}
		want := "http://otel.example:4318"
		if raw == "https://otel.example:4318/" {
			want = "https://otel.example:4318"
		}
		for _, signal := range []string{"traces", "metrics", "logs"} {
			if got := collectorEndpoint(s, signal); got != want+"/v1/"+signal {
				t.Errorf("got %s", got)
			}
		}
	}
	for _, raw := range []string{"https://user:fixture@otel.example", "https://otel.example?token=fixture", "ftp://otel.example", "https://", "https://otel.example/path"} {
		s := otel_settings.OtelSettings{Enable: true, CollectorUrl: raw}
		if s.Valid().IsSuccess() {
			t.Errorf("accepted %s", raw)
		}
	}
}
