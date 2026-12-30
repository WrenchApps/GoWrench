package integration_test

import (
	"bytes"
	"context"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"wrench/app"
	settings "wrench/app/manifest/application_settings"
	"wrench/app/manifest/otel_settings"
	"wrench/app/manifest/security"
)

func TestDocsGatewaySecurity(t *testing.T) {
	cfg := loadExample(t, "security-gateway")
	if err := cfg.PrepareSecurity(); err != nil {
		t.Fatal(err)
	}
	h := router(t, cfg)
	for _, c := range []struct {
		keys   []string
		status int
	}{
		{nil, 401}, {[]string{"wrong"}, 401}, {[]string{"local-demo-key", "extra"}, 401}, {[]string{"local-demo-key"}, 200},
	} {
		req := httptest.NewRequest("GET", "/orders", nil)
		for _, key := range c.keys {
			req.Header.Add("X-API-Key", key)
		}
		for _, key := range []string{"X-User-Id", "X-GoWrench-X-User-Id", "X-GoWrench-Authorization", "X-GoWrench-X-Request-Id", "X-Forwarded-For"} {
			req.Header.Set(key, "untrusted")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != c.status || w.Header().Get("X-Frame-Options") != "DENY" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatal(w)
		}
		verifyGatewayHeaders(t, req)
	}
}

func TestGatewayNetworks(t *testing.T) {
	cfg := loadExample(t, "security-gateway")
	cfg.SecurityPolicies = append(cfg.SecurityPolicies, security.Policy{ID: "office", TrustedProxies: []string{"10.0.0.0/8"}, Allow: []string{"192.0.2.0/24"}, Deny: []string{"192.0.2.8/32"}, Countries: []string{"BR"}})
	cfg.Api.Endpoints[0].SecurityPolicyID = "office"
	h := router(t, cfg)
	for _, c := range []struct {
		peer, xff, cc string
		status        int
	}{
		{"10.0.0.1:80", "192.0.2.7, 10.0.0.2", "BR", 200},
		{"10.0.0.1:80", "192.0.2.7, 192.0.2.8", "BR", 403},
		{"10.0.0.1:80", "192.0.2.7", "US", 403},
		{"10.0.0.1:80", "invalid", "BR", 403},
		{"192.0.2.7:80", "192.0.2.7", "BR", 403},
	} {
		req := httptest.NewRequest("GET", "/orders", nil)
		req.RemoteAddr = c.peer
		req.Header.Set("X-Forwarded-For", c.xff)
		req.Header.Set("X-Country-Code", c.cc)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != c.status {
			t.Fatalf("%+v got %d", c, w.Code)
		}
	}
}

func TestGatewayMerge(t *testing.T) {
	const api = "api: {defaultSecurityPolicyId: office}"
	const policies = "securityPolicies: [{id: office, allow: [192.0.2.0/24]}]"
	for _, pair := range [][2]string{{api, policies}, {policies, api}} {
		a, _ := settings.ParseToApplicationSetting([]byte(pair[0]))
		b, _ := settings.ParseToApplicationSetting([]byte(pair[1]))
		if a.Merge(b) != nil || a.PrepareSecurity() != nil {
			t.Fatal("merge")
		}
	}
	for _, raw := range []string{api, "api: {endpoints: [{securityPolicyId: invalid}]}", "securityPolicies: [{id: a},{id: a}]", "securityPolicies: [{id: a, deny: [bad]}]", "securityPolicies: [{id: a, apiKey: {ids: [missing]}}]", "securityPolicies: [{id: a, wafUrl: http://example.invalid}]", "securityPolicies: [{id: a, allowedCountries: [US]}]", "securityPolicies: [{id: a, antiReplay: {}}]", "securityPolicies: [{id: a, typo: true}]", "securityPolicies: [{id: a, introspection: {}}]", "securityPolicies: [{id: a, responseHeaders: {Location: bad}}]"} {
		a, err := settings.ParseToApplicationSetting([]byte(raw))
		if err == nil && a.PrepareSecurity() == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}

func TestGatewayKeyRules(t *testing.T) {
	cfg := loadExample(t, "security-gateway")
	k := &cfg.APIKeys[0]
	k.ExpiresAt = "2026-01-01T00:00:00Z"
	k.Scopes = nil
	g, err := cfg.Gateway()
	if err != nil {
		t.Fatal(err)
	}
	r := g.Rules["partner"]
	if _, code := r.Authenticate("local-demo-key", time.Unix(1, 0)); code != 403 {
		t.Fatal(code)
	}
	if _, code := r.Authenticate("local-demo-key", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)); code != 401 {
		t.Fatal(code)
	}
}

func TestGatewayAuditAndMask(t *testing.T) {
	cfg := loadExample(t, "security-gateway")
	cfg.Service.Otel = &otel_settings.OtelSettings{TraceTags: map[string]string{"customer": "private-fixture"}}
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	old, logger := app.Tracer, slog.Default()
	defer func() { app.Tracer = old; slog.SetDefault(logger); provider.Shutdown(context.Background()) }()
	app.Tracer = provider.Tracer("test")
	var logs bytes.Buffer
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	req := httptest.NewRequest("GET", "/orders?value=private-fixture", nil)
	req.Header.Set("X-API-Key", "local-demo-key")
	router(t, cfg).ServeHTTP(httptest.NewRecorder(), req)
	if !strings.Contains(logs.String(), `"consumer":"demo"`) || strings.Contains(logs.String(), "local-demo-key") || strings.Contains(logs.String(), "private-fixture") {
		t.Fatal("audit fields")
	}
	for _, span := range recorder.Ended() {
		for _, attr := range span.Attributes() {
			if attr.Key == "customer" && attr.Value.AsString() == "[REDACTED]" {
				return
			}
		}
	}
	t.Fatal("trace not masked")
}

func verifyGatewayHeaders(t *testing.T, req *http.Request) {
	t.Helper()
	for _, key := range []string{"X-API-Key", "X-User-Id", "X-GoWrench-X-User-Id", "X-GoWrench-Authorization"} {
		if req.Header.Get(key) != "" {
			t.Errorf("leaked %s", key)
		}
	}
	if req.Header.Get("X-GoWrench-X-Request-Id") != "untrusted" || req.Header.Get("X-Forwarded-For") != "192.0.2.1" {
		t.Fatal(req.Header)
	}
}
