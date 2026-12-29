package integration_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	settings "wrench/app/manifest/application_settings"
)

type failedReader struct{}

func (failedReader) Read(p []byte) (int, error) { return copy(p, "part"), errors.New("read failed") }

func TestHTTPLimits(t *testing.T) {
	for _, tc := range []struct {
		name, global, local, body string
		code, calls               int
	}{
		{"old", "", "", "12345", 200, 1},
		{"exact", "maxRequestBodySize: 4B, maxResponseBodySize: 4", "", "1234", 200, 1},
		{"chunked", "maxRequestBodySize: 4", "", "12345", 413, 0},
		{"declared", "maxRequestBodySize: 4", "", "12345", 413, 0},
		{"read failure", "", "", "", 500, 0},
		{"response", "maxResponseBodySize: 4", "", "12345", 502, 1},
		{"override", "maxRequestBodySize: 2, maxResponseBodySize: 2", "maxRequestBodySize: 5, maxResponseBodySize: 5", "12345", 200, 1},
		{"inherit", "maxRequestBodySize: 2, maxResponseBodySize: 2", "maxRequestBodySize: 5", "12345", 502, 1},
		{"slow", "requestTimeout: 100ms", "", "123", 504, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if tc.name == "slow" {
					w.WriteHeader(200)
					w.(http.Flusher).Flush()
					select {
					case <-r.Context().Done():
					case <-time.After(2 * time.Second):
					}
					return
				}
				fmt.Fprint(w, tc.body)
			}))
			defer dest.Close()
			route := "isProxy: true"
			path := "/proxy/work"
			method := ""
			if tc.name == "slow" || tc.name == "response" {
				route = "method: post"
				path = "/proxy"
				method = ", method: post"
			}
			cfg := install(t, parse(t, fmt.Sprintf(`service: {name: test, version: "1", http: {%s}}
api:
  endpoints: [{route: /proxy, %s, actionId: send, http: {%s}}]
actions:
  - id: send
    type: httpRequest
    http:
      request: {url: "%s/base"%s}`, tc.global, route, tc.local, dest.URL, method)))
			req := httptest.NewRequest("POST", path, strings.NewReader(tc.body))
			if tc.name == "chunked" {
				req.ContentLength = -1
			}
			if tc.name == "read failure" {
				req = httptest.NewRequest("POST", path, failedReader{})
			}
			w := httptest.NewRecorder()
			router(t, cfg).ServeHTTP(w, req)
			wantBody := tc.body
			if tc.code != 200 {
				wantBody = http.StatusText(tc.code)
				if w.Header().Get("Content-Type") != "text/plain" {
					t.Errorf("unexpected headers %v", w.Header())
				}
			}
			if w.Code != tc.code || int(calls.Load()) != tc.calls || w.Body.String() != wantBody {
				t.Fatalf("got %d %q headers %v calls %d", w.Code, w.Body.String(), w.Header(), calls.Load())
			}
		})
	}
}
func TestHTTPExample(t *testing.T) {
	h := router(t, loadExample(t, "http-limits"))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/echo", strings.NewReader("hello")))
	if w.Code != 200 || w.Body.String() != "hello" {
		t.Errorf("got %d %s", w.Code, w.Body)
	}
}

func TestInvalidHTTPConfig(t *testing.T) {
	for _, field := range []string{"readTimeout: -2s", "writeTimeout: 0s", "requestTimeout: abc", "idleTimeout: 1", "readHeaderTimeout: ''", "maxRequestBodySize: 0", "maxResponseBodySize: 20XB", "maxResponseBodySize: 9223372036854775807", "maxRequestBodySize: -1MB"} {
		if _, err := settings.ParseToApplicationSetting([]byte("service: {http: {" + field + "}}")); err == nil {
			t.Errorf("accepted %s", field)
		}
	}
	if _, err := settings.ParseToApplicationSetting([]byte("api: {endpoints: [{route: /x, http: {maxRequestBodySize: -2}}]}")); err == nil {
		t.Error("accepted invalid route limit")
	}
}
