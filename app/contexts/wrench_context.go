package contexts

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"wrench/app"
	settings "wrench/app/manifest/action_settings"
	api_settings "wrench/app/manifest/api_settings"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

type WrenchContext struct {
	SecurityHeaders   map[string]string
	MaskedTraceTags   []string
	ClientIP          string
	ConsumerID        string
	ResponseWriter    *http.ResponseWriter
	Request           *http.Request
	HasError          bool
	HasCache          bool
	HTTPResultUnknown bool
	StreamFailed      bool
	Unauthorized      bool
	Endpoint          *api_settings.EndpointSettings
	Tracer            trace.Tracer
	Meter             metric.Meter
}

// OutboundContext tracks client cancellation without canceling receipt storage.
func (w *WrenchContext) OutboundContext(ctx context.Context, span trace.Span) context.Context {
	if w.Request == nil {
		return ctx
	}
	return trace.ContextWithSpan(w.Request.Context(), span)
}

func (wrenchContext *WrenchContext) SetHasError(span trace.Span, msg string, err error) {
	span.RecordError(err)

	errorDescription := msg
	if err != nil {
		errorDescription = err.Error()
	}

	span.SetStatus(codes.Error, errorDescription)

	app.LogError(app.WrenchErrorLog{Message: msg, Error: err})
	wrenchContext.HasError = true
}

func (wrenchContext *WrenchContext) SetHasCache() {
	wrenchContext.HasCache = true
}

func (wrenchContext *WrenchContext) SetHasError2() {
	wrenchContext.HasError = true
}

func (wrenchContext *WrenchContext) GetSpan(ctx context.Context, action settings.ActionSettings) (context.Context, trace.Span) {
	traceSpanDisplay := fmt.Sprintf("actions[%v].[%v]", action.Id, action.Type)
	return wrenchContext.Tracer.Start(ctx, traceSpanDisplay)
}

func (wrenchContext *WrenchContext) GetSpan2(ctx context.Context, spanDisplay string) (context.Context, trace.Span) {
	return wrenchContext.Tracer.Start(ctx, spanDisplay)
}

func (wrenchContext *WrenchContext) GetContext(traceId string) context.Context {
	if len(traceId) > 0 {

		traceIdSpllited := strings.SplitN(traceId, "-", 4)
		if len(traceIdSpllited) < 3 {
			return context.Background()
		}

		traceID, _ := trace.TraceIDFromHex(traceIdSpllited[1])
		spanID, _ := trace.SpanIDFromHex(traceIdSpllited[2])

		parent := trace.NewSpanContext(trace.SpanContextConfig{
			TraceID:    traceID,
			SpanID:     spanID,
			TraceFlags: trace.FlagsSampled,
			Remote:     true,
		})

		return trace.ContextWithSpanContext(context.Background(), parent)

	} else {
		return context.Background()
	}
}

func (wrenchContext *WrenchContext) SetHasError3(span trace.Span, msg string, err error, httpStatusCode int, bodyContext *BodyContext) {
	wrenchContext.SetHasError(span, msg, err)
	bodyContext.HttpStatusCode = httpStatusCode
	bodyContext.SetBody([]byte(msg))
}

func (wrenchContext *WrenchContext) SetUnauthorized() {
	wrenchContext.Unauthorized = true
}
