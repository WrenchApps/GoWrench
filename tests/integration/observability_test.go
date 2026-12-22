package integration_test

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"wrench/app"
	api "wrench/app/manifest/api_settings"
)

func TestObservability(t *testing.T) {
	ctx := context.Background()
	for _, status := range []int{200, 401} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			recorder := tracetest.NewSpanRecorder()
			provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
			reader := sdkmetric.NewManualReader()
			metrics := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
			tracer, meter := app.Tracer, app.Meter
			t.Cleanup(func() {
				app.Tracer, app.Meter = tracer, meter
				if err := provider.Shutdown(ctx); err != nil {
					t.Error(err)
				}
				if err := metrics.Shutdown(ctx); err != nil {
					t.Error(err)
				}
			})
			app.Tracer = provider.Tracer("fixture")
			app.Meter = metrics.Meter("fixture")
			cfg := loadExample(t, "hello")
			if status == 401 {
				cfg.Api.Authorization = &api.AuthorizationSettings{Type: api.HMACAuthorizationType, Key: "fixture", Algorithm: "SHA-256", SignatureRef: "{{wrenchContext.request.headers.X-Signature}}", ConcatenateFields: []string{"order"}}
			}
			const secret = "fixture-private-marker"
			r := httptest.NewRequest("GET", "/hello", nil)
			r.Header.Set("X-Signature", secret)
			w := httptest.NewRecorder()
			router(t, cfg).ServeHTTP(w, r)
			if w.Code != status {
				t.Fatalf("status = %d, want %d", w.Code, status)
			}
			spans := recorder.Ended()
			want := 1
			if status == 200 {
				want = 2
			}
			if len(spans) != want || len(recorder.Started()) != want {
				t.Fatalf("started %d, ended %d, want %d", len(recorder.Started()), len(spans), want)
			}
			root := spans[len(spans)-1]
			if root.Name() != "Api http get /hello" || root.Parent().IsValid() {
				t.Fatalf("unexpected root %s", root.Name())
			}
			assertHTTPLabels(t, attribute.NewSet(root.Attributes()...), "server.", status)
			for _, s := range spans {
				if strings.Contains(fmt.Sprint(s.Attributes(), s.Events(), s.Status(), s.Name()), secret) {
					t.Error("credential in trace")
				}
				if s.SpanContext().TraceID() != root.SpanContext().TraceID() {
					t.Error("disconnected trace")
				}
			}
			if status == 200 && spans[0].Parent().SpanID() != root.SpanContext().SpanID() {
				t.Error("action did not inherit HTTP span")
			}
			var data metricdata.ResourceMetrics
			if err := reader.Collect(ctx, &data); err != nil {
				t.Fatal(err)
			}
			points := 0
			for _, scope := range data.ScopeMetrics {
				for _, m := range scope.Metrics {
					if m.Name != "gowrench_http_server_duration_ms" {
						continue
					}
					hist, ok := m.Data.(metricdata.Histogram[float64])
					if !ok {
						t.Fatal("expected duration histogram")
					}
					for _, dp := range hist.DataPoints {
						points++
						if dp.Count != 1 || dp.Sum < 0 {
							t.Errorf("invalid duration count=%d sum=%f", dp.Count, dp.Sum)
						}
						assertHTTPLabels(t, dp.Attributes, "http_server_", status)
						if strings.Contains(fmt.Sprint(dp.Attributes.ToSlice()), secret) {
							t.Error("credential in metric")
						}
					}
				}
			}
			if points != 1 {
				t.Fatalf("duration points = %d, want 1", points)
			}
		})
	}
}

func assertHTTPLabels(t *testing.T, attrs attribute.Set, prefix string, status int) {
	t.Helper()
	for key, want := range map[string]attribute.Value{"route": attribute.StringValue("/hello"), "method": attribute.StringValue("get"), "status_code": attribute.IntValue(status)} {
		got, ok := attrs.Value(attribute.Key(prefix + key))
		if !ok || got != want {
			t.Errorf("%s%s = %v, want %v", prefix, key, got, want)
		}
	}
}
