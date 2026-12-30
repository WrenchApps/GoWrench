package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
	"wrench/app"
	client "wrench/app/clients/http"
	"wrench/app/contexts"
	settings "wrench/app/manifest/action_settings"
	"wrench/app/manifest/security"
	"wrench/app/manifest/service_settings"
	"wrench/app/startup/token_credentials"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

type HttpRequestClientHandler struct {
	Outbound       *security.Outbound
	breaker        *circuitBreaker
	Next           Handler
	ActionSettings *settings.ActionSettings
	Service        *service_settings.ServiceSettings
}

func (handler *HttpRequestClientHandler) Do(ctx context.Context, wrenchContext *contexts.WrenchContext, bodyContext *contexts.BodyContext) {

	if (!wrenchContext.HasError || handler.ActionSettings.RunEvenIfFlowHasError) &&
		!wrenchContext.HasCache &&
		!wrenchContext.Unauthorized {

		start := time.Now()
		ctx, span := wrenchContext.GetSpan(ctx, *handler.ActionSettings)
		defer span.End()

		body, _err := bodyContext.GetBody(handler.ActionSettings)
		if _err != nil {
			wrenchContext.SetHasError3(span, "error getting body for http client request", _err, 500, bodyContext)
		} else {

			request := new(client.HttpClientRequestData)
			request.Outbound = handler.Outbound
			var local *service_settings.BodyLimits
			if wrenchContext.Endpoint != nil {
				local = wrenchContext.Endpoint.HTTP
			}
			limits := handler.Service.HTTPFor(local)
			request.Timeout = limits.RequestTimeout
			request.MaxResponseBodySize = limits.MaxResponseBodySize
			request.Body = body
			request.Method = handler.getMethod(wrenchContext)
			request.Url = handler.getUrl(wrenchContext, bodyContext)
			request.Insecure = handler.ActionSettings.Http.Request.Insecure
			request.TlsId = handler.ActionSettings.Http.Request.TlsId
			request.SetDefaultHeader(ctx)
			request.SetHeaders(contexts.GetCalculatedMap(handler.ActionSettings.Http.Request.Headers, wrenchContext, bodyContext, handler.ActionSettings))
			request.SetHeaders(handler.getPropagationHeader(wrenchContext))

			if len(handler.ActionSettings.Http.Request.TokenCredentialId) > 0 {
				tokenData := token_credentials.GetTokenCredentialById(handler.ActionSettings.Http.Request.TokenCredentialId)
				span.SetAttributes(attribute.String("gowrench.tokenCredentials.id", handler.ActionSettings.Http.Request.TokenCredentialId))
				if tokenData != nil {
					bearerToken := strings.Trim(fmt.Sprintf("%s %s", tokenData.TokenType, tokenData.AccessToken), " ")
					if len(tokenData.HeaderName) == 0 {
						request.SetHeader("Authorization", bearerToken)
					} else {
						request.SetHeader(tokenData.HeaderName, bearerToken)
					}
				}
			}

			// A write does not prove that the destination committed the operation.
			// Keep this signal local to the individual HTTP action.
			// Cancel the outbound call with its caller. Receipt storage still uses
			// the chain context if the destination may have committed a write.
			requestCtx := wrenchContext.OutboundContext(ctx, span)
			var sent atomic.Bool
			if wrenchContext.Endpoint != nil && wrenchContext.Endpoint.IdempId != "" {
				requestCtx = httptrace.WithClientTrace(requestCtx, &httptrace.ClientTrace{
					WroteHeaders: func() { sent.Store(true) },
				})
			}
			var response *client.HttpClientResponseData
			var err error
			var attempt circuitAttempt
			allowed := true
			if handler.breaker != nil {
				attempt, allowed = handler.breaker.admit(time.Now())
			}
			if !allowed {
				err = errors.New("circuit open")
			} else if wrenchContext.Endpoint != nil && wrenchContext.Endpoint.StreamResponse {
				if request.Timeout > 0 {
					var cancel context.CancelFunc
					requestCtx, cancel = context.WithTimeout(requestCtx, request.Timeout)
					defer cancel()
				}
				var upstream *http.Response
				upstream, err = client.OpenResponse(requestCtx, request)
				if err == nil {
					defer upstream.Body.Close()
					response = &client.HttpClientResponseData{StatusCode: upstream.StatusCode, HttpClientResponse: upstream}
					bodyContext.ResponseStream = upstream.Body
				}
			} else {
				response, err = client.HttpClientDo(requestCtx, request)
			}

			if attempt.circuit != nil {
				if bodyContext.ResponseStream != nil {
					defer func() {
						attempt.finish(time.Now(), classifyResponse(wrenchContext, response, wrenchContext.StreamFailed))
					}()
				} else {
					attempt.finish(time.Now(), classifyResponse(wrenchContext, response, err != nil))
				}
			}

			if err != nil {
				if sent.Load() {
					wrenchContext.HTTPResultUnknown = true
				}
				status := http.StatusBadGateway
				if !allowed {
					status = http.StatusServiceUnavailable
				} else if request.Timeout > 0 && errors.Is(err, context.DeadlineExceeded) {
					status = http.StatusGatewayTimeout
				}
				// Transport errors may contain the complete URL, including credentials.
				integrationError(wrenchContext, bodyContext, span, status, http.StatusText(status), nil)
			} else {
				if response.StatusCode > 399 {
					err = fmt.Errorf("response_status_code: %d", response.StatusCode)

					wrenchContext.SetHasError(span, "request client return one error", err)
				}

				bodyContext.SetBodyAction(handler.ActionSettings, response.Body)

				bodyContext.HttpStatusCode = response.StatusCode
				if handler.ActionSettings.Http.Response != nil {
					bodyContext.SetHeaders(handler.ActionSettings.Http.Response.MapFixedHeaders)
					bodyContext.SetHeaders(mapHttpResponseHeaders(response, handler.ActionSettings.Http.Response.MapResponseHeaders))
				}
			}

			origin, authority := telemetryDestination(request.Url)
			handler.setTraceSpanAttributes(span, bodyContext.HttpStatusCode, origin, request.Method, request.Insecure)

			if bodyContext.ResponseStream != nil {
				defer func() {
					handler.metricRecord(ctx, time.Since(start).Seconds()*1000, bodyContext.HttpStatusCode, authority, request.Method)
				}()
			} else {
				handler.metricRecord(ctx, time.Since(start).Seconds()*1000, bodyContext.HttpStatusCode, authority, request.Method)
			}
		}
	}

	if handler.Next != nil {
		handler.Next.Do(ctx, wrenchContext, bodyContext)
	}
}

func (handler *HttpRequestClientHandler) metricRecord(ctx context.Context, duration float64, statusCode int, authority, method string) {
	app.HttpClientDurantion.Record(ctx, duration,
		metric.WithAttributes(
			attribute.Int("http_client_status_code", statusCode),
			attribute.String("http_client_method", method),
			attribute.String("http_client_authority", authority),
			attribute.String("instance", app.GetInstanceID()),
		),
	)
}

func telemetryDestination(raw string) (string, string) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return "", ""
	}
	return u.Scheme + "://" + u.Host, u.Host
}

func (handler *HttpRequestClientHandler) setTraceSpanAttributes(span trace.Span, statusCode int, url string, method string, insecure bool) {
	span.SetAttributes(
		attribute.Int("http.status_code", statusCode),
		attribute.String("http.url", url),
		attribute.String("http.method", method),
		attribute.Bool("http.insecure", insecure),
	)
}

func (handler *HttpRequestClientHandler) SetNext(next Handler) {
	handler.Next = next
}

func (handler *HttpRequestClientHandler) getMethod(wrenchContext *contexts.WrenchContext) string {

	if !wrenchContext.Endpoint.IsProxy {
		return string(handler.ActionSettings.Http.Request.Method)
	} else {
		return wrenchContext.Request.Method
	}
}

func (handler *HttpRequestClientHandler) getUrl(wrenchContext *contexts.WrenchContext, bodyContext *contexts.BodyContext) string {

	if !wrenchContext.Endpoint.IsProxy {

		urlArray := strings.Split(handler.ActionSettings.Http.Request.Url, "/")

		for i, urlValue := range urlArray {
			if contexts.IsCalculatedValue(urlValue) {
				calculatedValue := fmt.Sprint(contexts.GetCalculatedValue(urlValue, wrenchContext, bodyContext, handler.ActionSettings))
				if len(calculatedValue) > 1 && calculatedValue[0] == '/' {
					calculatedValue = calculatedValue[1:]
				}

				urlArray[i] = calculatedValue
			}
		}
		return strings.Join(urlArray, "/")

	} else {
		prefix := wrenchContext.Endpoint.Route
		routeTriggered := wrenchContext.Request.RequestURI

		routeWithoutPrefix := strings.Replace(routeTriggered, prefix, "", 1)
		return handler.ActionSettings.Http.Request.Url + routeWithoutPrefix
	}
}

func mapHttpResponseHeaders(response *client.HttpClientResponseData, mapResponseHeader []string) map[string]string {

	if mapResponseHeader == nil {
		return nil
	}
	mapResponseHeaderResult := make(map[string]string)

	for _, mapHeader := range mapResponseHeader {
		mapSplitted := strings.Split(mapHeader, ":")
		sourceKey := mapSplitted[0]
		var destinationKey string
		if len(mapSplitted) > 1 {
			destinationKey = mapSplitted[1]
		}

		if len(destinationKey) == 0 {
			destinationKey = sourceKey
		}

		headerValue := response.HttpClientResponse.Header.Get(sourceKey)
		mapResponseHeaderResult[destinationKey] = headerValue
	}

	return mapResponseHeaderResult
}

func (handler *HttpRequestClientHandler) getPropagationHeader(wrenchContext *contexts.WrenchContext) map[string]interface{} {
	header := wrenchContext.Request.Header
	prefix := strings.ToLower(handler.Service.GetConfigHttpHeadersPrefixPropagation())

	var mapHeader map[string]interface{}

	for key, values := range header {
		keyLower := strings.ToLower(key)

		if strings.HasPrefix(keyLower, prefix) {
			for _, value := range values {
				if mapHeader == nil {
					mapHeader = make(map[string]interface{})
				}
				newKey := strings.TrimPrefix(keyLower, prefix)
				mapHeader[newKey] = value
			}
		}
	}

	return mapHeader
}
