package integration_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	"testing"
	"time"
)

func TestResilience(t *testing.T) {
	waiting := make(chan struct{}, 1)
	release := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Header.Get("Case") {
		case "slow":
			waiting <- struct{}{}
			<-release
			io.WriteString(w, "released")
		case "html":
			w.WriteHeader(502)
			io.WriteString(w, "<html>offline</html>")
		case "truncated":
			io.WriteString(w, `{"open":`)
		case "partial":
			w.Header().Set("Content-Length", "100")
			io.WriteString(w, "partial")
		case "empty":
			w.WriteHeader(204)
		default:
			io.WriteString(w, `{"ok":true}`)
		}
	}))
	defer upstream.Close()
	cfg := parse(t, fmt.Sprintf(`service: {name: resilience, version: "1"}
api:
  endpoints:
    - {route: /call, method: get, actionId: remote}
    - {route: /alive, method: get, actionId: alive}
actions:
  - id: remote
    type: httpRequest
    http:
      request: {url: "%s", method: get}
  - id: alive
    type: httpRequestMock
    http:
      mock: {statusCode: 200, body: "alive", contentType: text/plain}`, upstream.URL))
	h := router(t, install(t, cfg))
	server := httptest.NewServer(h)
	defer server.Close()
	client := server.Client()
	client.Timeout = 4 * time.Second
	call := func(path, scenario string) (int, string, error) {
		r, err := http.NewRequest("GET", server.URL+path, nil)
		if err != nil {
			return 0, "", err
		}
		r.Header.Set("X-GoWrench-Case", scenario)
		r.Close = true
		res, err := client.Do(r)
		if err != nil {
			return 0, "", err
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		return res.StatusCode, string(data), err
	}
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"partial", 502, "Bad Gateway"}, {"html", 502, "<html>offline</html>"}, {"truncated", 200, `{"open":`}, {"empty", 204, ""}, {"good", 200, `{"ok":true}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, body, err := call("/call", tc.name)
			if err != nil || status != tc.status || body != tc.body {
				t.Fatalf("got %d %q %v, want %d %q", status, body, err, tc.status, tc.body)
			}
		})
	}
	t.Run("slow request does not block another route", func(t *testing.T) {
		finished := make(chan struct{})
		go func() {
			defer close(finished)
			status, body, err := call("/call", "slow")
			if status != 200 || body != "released" || err != nil {
				t.Errorf("slow request: %d %q %v", status, body, err)
			}
		}()
		defer func() {
			close(release)
			<-finished
		}()
		select {
		case <-waiting:
		case <-time.After(2 * time.Second):
			t.Fatal("upstream never received request")
		}
		if status, body, err := call("/alive", ""); err != nil || status != 200 || body != "alive" {
			t.Fatalf("independent request: %d %q %v", status, body, err)
		}
	})
	upstream.Close()
	t.Run("offline", func(t *testing.T) {
		status, body, err := call("/call", "offline")
		if err != nil || status != http.StatusBadGateway || body != "Bad Gateway" {
			t.Fatalf("expected controlled 502, got %d %q %v", status, body, err)
		}
		if status, body, err = call("/alive", ""); err != nil || status != 200 || body != "alive" {
			t.Fatalf("independent route: %d %q %v", status, body, err)
		}
	})
}
