package integration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"wrench/app"
)

func TestIsolation(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	previous := app.Tracer
	app.Tracer = provider.Tracer("isolation")
	t.Cleanup(func() {
		app.Tracer = previous
		if err := provider.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})
	cfg := parse(t, `service:
  name: isolation
  version: "1"
  otel:
    traceTags: {order: "{{id}}"}
api:
  endpoints: [{route: /check, method: post, flowActionId: [snapshot, echo]}]
actions:
  - id: snapshot
    type: funcVarContext
    body: {preserveCurrentBody: true}
    func:
      vars: {owner: "{{wrenchContext.request.headers.X-Owner}}", order: "{{id}}"}
  - id: echo
    type: httpRequestMock
    http:
      mock: {statusCode: 200, mirrorBody: true, contentType: application/json}
    trigger:
      after: {contractMapId: enrich}
contract:
  maps:
    - id: enrich
      new:
        - "owner:{{bodyContext.actions.snapshot.owner}}"
        - "copy:{{bodyContext.actions.snapshot.order}}"
        - "token:{{wrenchContext.request.headers.X-Fixture}}"`)
	h := router(t, install(t, cfg))
	const n = 64
	var ready, done sync.WaitGroup
	ready.Add(n)
	done.Add(n)
	start := make(chan struct{})
	for i := range n {
		go func() {
			defer done.Done()
			id := fmt.Sprintf("order-%d", i)
			owner := fmt.Sprintf("user-%d", i)
			token := fmt.Sprintf("synthetic-%d", i)
			req := httptest.NewRequest("POST", "/check", strings.NewReader(fmt.Sprintf(`{"id":%q}`, id)))
			req.Header.Set("X-Owner", owner)
			req.Header.Set("X-Fixture", token)
			req.Header.Set("Tracestate", fmt.Sprintf("00-%032x-%016x-01", i+1, i+1))
			w := httptest.NewRecorder()
			ready.Done()
			<-start
			h.ServeHTTP(w, req)
			var got map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != 200 || len(got) != 4 || got["id"] != id || got["owner"] != owner || got["copy"] != id || got["token"] != token {
				t.Errorf("request %d: got %d %s (%v)", i, w.Code, w.Body, err)
			}
		}()
	}
	ready.Wait()
	close(start)
	done.Wait()
	orders := make(map[string]string, n)
	for _, span := range recorder.Ended() {
		if !span.Parent().IsRemote() {
			continue
		}
		attrs := attribute.NewSet(span.Attributes()...)
		order, _ := attrs.Value("order")
		orders[span.SpanContext().TraceID().String()] = order.AsString()
	}
	for i := range n {
		if got := orders[fmt.Sprintf("%032x", i+1)]; got != fmt.Sprintf("order-%d", i) {
			t.Errorf("request %d: trace tagged with %q", i, got)
		}
	}
}
