package contexts_test

import (
	"context"
	"go.opentelemetry.io/otel/trace"
	"net/http/httptest"
	"testing"
	"time"
	"wrench/app/contexts"
)

func TestOutboundContext(t *testing.T) {
	parent, stop := context.WithTimeout(context.Background(), time.Minute)
	defer stop()
	w := contexts.WrenchContext{Request: httptest.NewRequestWithContext(parent, "POST", "/", nil)}
	chain := w.GetContext("invalid")
	span := trace.SpanFromContext(trace.ContextWithSpanContext(chain, trace.NewSpanContext(trace.SpanContextConfig{TraceID: trace.TraceID{1}, SpanID: trace.SpanID{2}})))
	out := w.OutboundContext(chain, span)
	deadline, _ := parent.Deadline()
	if got, ok := out.Deadline(); !ok || !got.Equal(deadline) || !trace.SpanContextFromContext(out).Equal(span.SpanContext()) {
		t.Fatal("deadline or trace context lost")
	}
	stop()
	if out.Err() != context.Canceled || chain.Err() != nil {
		t.Fatal("cancellation did not stay local to publication")
	}
}
