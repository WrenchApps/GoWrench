package handlers

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"wrench/app"
	contexts "wrench/app/contexts"
	settings "wrench/app/manifest/api_settings"
	"wrench/app/manifest/otel_settings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

type RequestDelegate struct {
	Endpoint *settings.EndpointSettings
	Otel     *otel_settings.OtelSettings
}

func (request *RequestDelegate) HttpHandler(w http.ResponseWriter, r *http.Request) {

	start := time.Now()
	bodyContext := new(contexts.BodyContext)
	wrenchContext := new(contexts.WrenchContext)

	traceId := getHeader(r, "Tracestate")
	ctx := wrenchContext.GetContext(traceId)

	var chain = ChainStatic.GetStatic()
	chainKey := chain.GetChainKey(string(request.Endpoint.Method), request.Endpoint.Route)
	var handler = chain.GetHandler(chainKey)

	wrenchContext.Tracer = app.Tracer
	wrenchContext.Meter = app.Meter
	wrenchContext.Endpoint = request.Endpoint
	wrenchContext.ResponseWriter = &w
	wrenchContext.Request = r

	traceDisplay := "Api http " + string(request.Endpoint.Method) + " " + request.Endpoint.Route
	ctx, span := wrenchContext.GetSpan2(ctx, traceDisplay)
	defer span.End()

	defer func() {
		method := string(request.Endpoint.Method)
		request.setSpanAttributes(span, request.Endpoint.Route, method, bodyContext.HttpStatusCode)
		duration := time.Since(start).Seconds() * 1000
		request.metricRecord(ctx, duration, request.Endpoint.Route, method, bodyContext.HttpStatusCode)
	}()
	handler.Do(ctx, wrenchContext, bodyContext)

	request.setTraceTags(span, wrenchContext, bodyContext)
}

func (request *RequestDelegate) setTraceTags(span trace.Span, wrenchContext *contexts.WrenchContext, bodyContext *contexts.BodyContext) {
	if request.Otel == nil {
		return
	}

	for key, value := range request.Otel.TraceTags {
		if sensitiveTraceTag(key) || sensitiveTraceTag(value) {
			continue
		}
		if slices.Contains(wrenchContext.MaskedTraceTags, key) {
			span.SetAttributes(attribute.String(key, "[REDACTED]"))
			continue
		}
		tagValue := contexts.GetCalculatedValue(value, wrenchContext, bodyContext, nil)
		switch tagValue.(type) {
		case string, bool, float64, int, int64:
			value := fmt.Sprint(tagValue)
			if len(value) > 0 && !sensitiveTraceTag(value) {
				span.SetAttributes(attribute.String(key, value))
			}
		}
	}
}

var tagSeparators = strings.NewReplacer("-", "", "_", "", ".", "", " ", "")

func sensitiveTraceTag(value string) bool {
	normalized := tagSeparators.Replace(strings.ToLower(value))
	for _, term := range []string{"authorization", "cookie", "token", "password", "passwd", "secret", "apikey", "signature", "credential", "privatekey", "bearer", "requestheaders", "requestquery", "requesturi", "responseheaders", "requestbody", "responsebody"} {
		if strings.Contains(normalized, term) {
			return true
		}
	}
	return false
}

func (handler *RequestDelegate) metricRecord(ctx context.Context, duration float64, route string, method string, statusCode int) {
	app.HttpServerDuration.Record(ctx, duration,
		metric.WithAttributes(
			attribute.String("http_server_route", route),
			attribute.String("http_server_method", method),
			attribute.Int("http_server_status_code", statusCode),
			attribute.String("instance", app.GetInstanceID()),
		),
	)
}

func (handler *RequestDelegate) setSpanAttributes(span trace.Span, route string, method string, statusCode int) {
	span.SetAttributes(
		attribute.String("server.route", route),
		attribute.String("server.method", method),
		attribute.Int("server.status_code", statusCode),
		attribute.String("instance", app.GetInstanceID()),
	)
}

func (request *RequestDelegate) SetEndpoint(endpoint *settings.EndpointSettings) {
	request.Endpoint = endpoint
}

func getHeader(r *http.Request, headerName string) string {
	traceIdArray := r.Header[headerName]
	traceId := ""

	if len(traceIdArray) > 0 {
		traceId = traceIdArray[0]
	}

	return traceId
}
