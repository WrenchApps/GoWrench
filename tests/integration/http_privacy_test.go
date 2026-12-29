package integration_test

import (
	"bytes"
	"context"
	"fmt"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"wrench/app"
)

func TestHTTPPrivacy(t *testing.T) {
	const marker = "private-fixture-marker"
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	old, out := app.Tracer, log.Writer()
	defer func() { app.Tracer = old; log.SetOutput(out); provider.Shutdown(context.Background()) }()
	var logs bytes.Buffer
	log.SetOutput(&logs)
	app.Tracer = provider.Tracer("privacy")
	dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(400); fmt.Fprint(w, marker) }))
	defer dest.Close()
	cfg := install(t, parse(t, fmt.Sprintf(`service:
  name: privacy
  version: "1"
  otel:
    traceTags:
      auth: "{{wrenchContext.request.headers.Authorization}}"
      cookie: "{{wrenchContext.request.headers.Cookie}}"
      safe: "visible"
api:
  endpoints: [{route: /proxy, isProxy: true, actionId: send}]
actions:
  - id: send
    type: httpRequest
    http:
      request: {url: "%s"}`, dest.URL)))
	h := router(t, cfg)
	for _, status := range []int{400, 502} {
		if status == 502 {
			dest.Close()
		}
		r := httptest.NewRequest("GET", "/proxy/"+marker+"?token="+marker, nil)
		r.Header.Set("Authorization", "Bearer "+marker)
		r.Header.Set("Cookie", "session="+marker)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status || status == 400 && w.Body.String() != marker {
			t.Fatalf("unexpected response %d", w.Code)
		}
	}
	if strings.Contains(logs.String(), marker) {
		t.Error("private data logged")
	}
	assertTracePrivacy(t, recorder, marker, dest.URL)
}

func assertTracePrivacy(t *testing.T, recorder *tracetest.SpanRecorder, marker, destination string) {
	t.Helper()
	var safe, origin bool
	for _, span := range recorder.Ended() {
		if strings.Contains(fmt.Sprint(span.Attributes(), span.Events(), span.Status(), span.Name()), marker) {
			t.Error("private data exported")
		}
		for _, a := range span.Attributes() {
			if a.Key == "safe" && a.Value.AsString() == "visible" {
				safe = true
			}
			if a.Key == "http.url" && a.Value.AsString() == destination {
				origin = true
			}
		}
	}
	if !safe || !origin {
		t.Error("lost safe attributes")
	}
}
