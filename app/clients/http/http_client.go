package client_http

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"syscall"
	"time"
	"wrench/app/manifest/security"
	"wrench/app/startup/tls_load"

	"go.opentelemetry.io/otel/trace"
)

type profile struct {
	outbound *security.Outbound
	insecure bool
	tlsID    string
}

var clientsMu sync.RWMutex
var clients = make(map[profile]*http.Client)

func CloseIdleConnections() {
	clientsMu.RLock()
	defer clientsMu.RUnlock()
	for _, c := range clients {
		c.CloseIdleConnections()
	}
}

func GetHttpClient(request *HttpClientRequestData) (*http.Client, error) {
	clientKey := profile{outbound: request.Outbound, insecure: request.Insecure, tlsID: request.TlsId}
	clientsMu.RLock()
	cached := clients[clientKey]
	clientsMu.RUnlock()
	if cached != nil {
		return cached, nil
	}

	clientsMu.Lock()
	defer clientsMu.Unlock()

	client := clients[clientKey]
	if client != nil {
		return client, nil
	}

	var tlsConfig *tls.Config

	if len(request.TlsId) > 0 {
		tlsConfigById, tlsErr := tls_load.GetTlsConfigById(request.TlsId)

		if tlsErr != nil {
			return nil, tlsErr
		}

		// Clients with different verification settings can use the same TLS ID.
		tlsConfig = tlsConfigById.Clone()
	}

	if tlsConfig == nil {
		tlsConfig = &tls.Config{}
	}

	tlsConfig.InsecureSkipVerify = request.Insecure

	client = &http.Client{
		Transport: &http.Transport{
			TLSClientConfig:     tlsConfig,
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 16,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	if policy := request.Outbound; policy != nil {
		// Control runs for each resolved address immediately before connect.
		// Checking the socket target avoids a second DNS lookup after validation.
		dialer := &net.Dialer{Control: func(_, address string, _ syscall.RawConn) error {
			addr, err := netip.ParseAddrPort(address)
			if err != nil || !policy.AllowsIP(addr.Addr()) {
				return errors.New("outbound address denied")
			}
			return nil
		}}
		client.Transport.(*http.Transport).DialContext = dialer.DialContext
		client.CheckRedirect = func(*http.Request, []*http.Request) error {
			return errors.New("outbound redirect denied")
		}
	}
	clients[clientKey] = client
	return client, nil
}

type HttpClientRequestData struct {
	Outbound            *security.Outbound
	Timeout             time.Duration
	MaxResponseBodySize int64
	Url                 string
	Method              string
	Body                []byte
	Headers             map[string]string
	Insecure            bool
	TlsId               string
}

type HttpClientResponseData struct {
	Body               []byte
	Headers            map[string]string
	StatusCode         int
	HttpClientResponse *http.Response
}

func (httpClientRequestData *HttpClientRequestData) SetDefaultHeader(ctx context.Context) {
	spanContext := trace.SpanContextFromContext(ctx)
	traceId := spanContext.TraceID().String()
	traceparent := fmt.Sprintf("00-%s-%s-%s", traceId, spanContext.SpanID(), "01")
	httpClientRequestData.SetHeader("traceparent", traceparent)

	if _, err := httpClientRequestData.GetHeaderValue("Content-Type"); err != nil {
		httpClientRequestData.SetHeader("Content-Type", "application/json")
	}
}

func (httpClientRequestData *HttpClientRequestData) SetHeaders(headers map[string]interface{}) {
	if headers != nil {
		if httpClientRequestData.Headers == nil {
			httpClientRequestData.Headers = make(map[string]string)
		}

		for key, value := range headers {
			httpClientRequestData.Headers[key] = fmt.Sprint(value)
		}
	}
}

func (httpResponse *HttpClientResponseData) StatusCodeSuccess() bool {
	return httpResponse.StatusCode <= 399
}

func (httpClientRequestData *HttpClientRequestData) SetHeader(key string, value string) {
	if len(key) > 0 {
		if httpClientRequestData.Headers == nil {
			httpClientRequestData.Headers = make(map[string]string)
		}

		httpClientRequestData.Headers[key] = value
	}
}

func (httpClientRequestData *HttpClientRequestData) GetHeaderValue(key string) (string, error) {
	if len(key) > 0 && httpClientRequestData.Headers != nil {
		value := httpClientRequestData.Headers[key]
		if value != "" {
			return value, nil
		}
	}
	return "", fmt.Errorf("header key '%s' not found ", key)
}

func HttpClientDo(ctx context.Context, request *HttpClientRequestData) (*HttpClientResponseData, error) {
	if request.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, request.Timeout)
		defer cancel()
	}
	resp, err := OpenResponse(ctx, request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var reader io.Reader = resp.Body
	if request.MaxResponseBodySize > 0 {
		reader = io.LimitReader(reader, request.MaxResponseBodySize+1)
	}
	respBody, err := ReadBody(reader, resp.ContentLength, request.MaxResponseBodySize)
	if err != nil {
		return nil, err
	}
	if request.MaxResponseBodySize > 0 && int64(len(respBody)) > request.MaxResponseBodySize {
		return nil, fmt.Errorf("upstream response exceeds configured size")
	}
	return &HttpClientResponseData{Body: respBody, StatusCode: resp.StatusCode, HttpClientResponse: resp}, nil
}

// ReadBody uses the declared length only as a bounded allocation hint.
// Callers enforce any byte limit on the reader itself.
func ReadBody(reader io.Reader, length, limit int64) ([]byte, error) {
	if length < 32<<10 || length > 4<<20 || (limit > 0 && length > limit) {
		return io.ReadAll(reader)
	}
	var buf bytes.Buffer
	// Require actual progress before reserving space based on an untrusted header.
	const prefix = 32 << 10
	buf.Grow(prefix + bytes.MinRead)
	if n, err := buf.ReadFrom(io.LimitReader(reader, prefix)); err != nil || n < prefix {
		return buf.Bytes(), err
	}
	buf.Grow(int(length) - prefix + bytes.MinRead)
	_, err := buf.ReadFrom(reader)
	return buf.Bytes(), err
}

// OpenResponse leaves the deadline and response body lifetime to the caller.
func OpenResponse(ctx context.Context, request *HttpClientRequestData) (*http.Response, error) {
	client, err := GetHttpClient(request)

	if err != nil {
		return nil, err
	}

	method := strings.ToUpper(request.Method)
	var body io.Reader = nil

	if request.Body != nil {
		body = bytes.NewBuffer(request.Body)
	}

	req, err := http.NewRequestWithContext(ctx, method, request.Url, body)

	if err != nil {
		return nil, err
	}

	if request.Outbound != nil && (request.Insecure || !request.Outbound.AllowsOrigin(req.URL)) {
		return nil, errors.New("outbound origin or insecure TLS denied")
	}
	header := req.Header
	if request.Headers != nil {
		for key, value := range request.Headers {
			header.Set(key, value)
		}
	}

	return client.Do(req)
}
