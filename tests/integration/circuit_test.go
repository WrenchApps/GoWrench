package integration_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	settings "wrench/app/manifest/application_settings"
)

func TestCircuitCallerCancellationAndTimeout(t *testing.T) {
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	}))
	defer upstream.Close()
	manifest := strings.Replace(breakerYAML(upstream.URL, "enabled: true, failureThreshold: 1"), "name: resilience", "name: resilience, http: {requestTimeout: 150ms}", 1)
	h := router(t, install(t, parse(t, manifest)))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, "GET", "/direct", nil))
	for _, want := range []int{504, 503} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/direct", nil))
		if w.Code != want || calls.Load() != 1 {
			t.Fatalf("want %d, got %d, calls %d", want, w.Code, calls.Load())
		}
	}
}

func breakerYAML(url, options string) string {
	return fmt.Sprintf(`service: {name: resilience, version: "1"}
api:
  endpoints:
    - {route: /direct, method: get, actionId: call}
    - {route: /proxy, isProxy: true, actionId: call}
    - {route: /other, method: get, actionId: separate}
actions:
  - id: call
    type: httpRequest
    http:
      request:
        method: get
        url: "%s"
        circuitBreaker: {%s}
  - id: separate
    type: httpRequest
    http:
      request:
        method: get
        url: "%s"
        circuitBreaker: {enabled: true, failureThreshold: 1}`, url, options, url)
}

func TestCircuitHTTP(t *testing.T) {
	var calls, status atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(int(status.Load()))
	}))
	defer upstream.Close()
	cfg := install(t, parse(t, breakerYAML(upstream.URL, "enabled: true, failureThreshold: 2, openTimeout: 250ms, halfOpenRequests: 2")))
	h := router(t, cfg)
	check := func(route string, code, want, count int) {
		t.Helper()
		status.Store(int32(code))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
		if w.Code != want || int(calls.Load()) != count {
			t.Fatalf("%s status %d calls %d want %d/%d", route, w.Code, calls.Load(), want, count)
		}
		if want == 503 && (w.Body.String() != "Service Unavailable" || w.Header().Get("Content-Type") != "text/plain") {
			t.Errorf("unexpected rejection %v", w)
		}
	}
	check("/direct", 500, 500, 1)
	check("/direct", 404, 404, 2)
	check("/proxy/test", 500, 500, 3)
	check("/direct", 502, 502, 4)
	check("/proxy/test", 200, 503, 4)
	check("/other", 200, 200, 5)
	time.Sleep(260 * time.Millisecond)
	check("/direct", 201, 201, 6)
	check("/proxy/test", 200, 200, 7)
	check("/direct", 500, 500, 8)
	check("/direct", 200, 200, 9)
}

func TestCircuitSettings(t *testing.T) {
	cfg := parse(t, breakerYAML("http://example.invalid", "enabled: true"))
	c := cfg.Actions[0].Http.Request.CircuitBreaker
	if c.FailureThreshold != 5 || c.OpenTimeout != 30*time.Second || c.HalfOpenRequests != 2 {
		t.Fatalf("defaults %+v", c)
	}
	for _, value := range []string{"failureThreshold: 0", "halfOpenRequests: -1", "openTimeout: 0s", "openTimeout: -1s"} {
		cfg := parse(t, breakerYAML("http://example.invalid", "enabled: true, "+value))
		if !strings.Contains(strings.Join(cfg.ValidateCircuitBreakers().GetErrors(), ","), "actions[call].http.request.circuitBreaker") {
			t.Errorf("accepted %s", value)
		}
	}
	if _, err := settings.ParseToApplicationSetting([]byte(breakerYAML("http://example.invalid", "openTimeout: bad"))); err == nil {
		t.Fatal("invalid duration accepted")
	}
}

func TestCircuitTransportFailure(t *testing.T) {
	dest := httptest.NewServer(http.NotFoundHandler())
	dest.Close()
	for _, tc := range []struct {
		enabled string
		want    int
	}{{"true", 503}, {"false", 502}} {
		h := router(t, install(t, parse(t, breakerYAML(dest.URL, "enabled: "+tc.enabled+", failureThreshold: 1"))))
		for _, want := range []int{502, tc.want} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/direct", nil))
			if w.Code != want {
				t.Fatalf("enabled %s got %d want %d", tc.enabled, w.Code, want)
			}
		}
	}
}
