package integration_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"wrench/app/manifest/action_settings"
	"wrench/app/manifest/action_settings/http_settings"
	"wrench/app/manifest/action_settings/trigger_settings"
	settings "wrench/app/manifest/application_settings"
	"wrench/app/manifest/otel_settings"
	"wrench/app/manifest/service_settings"
)

func streamingConfig(t testing.TB, url string) *settings.ApplicationSettings {
	t.Helper()
	cfg, err := settings.ParseToApplicationSetting([]byte(fmt.Sprintf(`service: {name: streaming, version: "1"}
api:
  endpoints: [{route: /proxy, isProxy: true, streamResponse: true, actionId: send}]
actions:
  - id: send
    type: httpRequest
    http:
      request: {url: "%s/base"}`, url)))
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestStreamingProxy(t *testing.T) {
	for _, mode := range []string{"complete", "truncated", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			release := make(chan struct{})
			canceled := make(chan struct{})
			dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Length", "6")
				w.Header().Set("X-Upstream", "ok")
				w.WriteHeader(201)
				io.WriteString(w, "one")
				w.(http.Flusher).Flush()
				select {
				case <-release:
					if mode == "complete" {
						io.WriteString(w, "two")
					}
				case <-r.Context().Done():
					close(canceled)
				case <-time.After(5 * time.Second):
				}
			}))
			defer dest.Close()
			cfg := streamingConfig(t, dest.URL)
			cfg.Actions[0].Http.Response = &http_settings.HttpResponseSettings{MapResponseHeaders: []string{"X-Upstream:X-Result"}}
			server := httptest.NewServer(router(t, install(t, cfg)))
			defer server.Close()
			c := server.Client()
			c.Timeout = 3 * time.Second
			resp, err := c.Get(server.URL + "/proxy/data")
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			buf := make([]byte, 3)
			if _, err = io.ReadFull(resp.Body, buf); err != nil || string(buf) != "one" || resp.StatusCode != 201 || resp.Header.Get("X-Result") != "ok" {
				t.Fatalf("first chunk: %q %v %v", buf, resp, err)
			}
			if mode == "cancel" {
				resp.Body.Close()
				select {
				case <-canceled:
				case <-time.After(2 * time.Second):
					t.Error("upstream not canceled")
				}
				return
			}
			close(release)
			rest, err := io.ReadAll(resp.Body)
			if mode == "complete" && (err != nil || string(rest) != "two") {
				t.Errorf("tail %q %v", rest, err)
			}
			if mode == "truncated" && err == nil {
				t.Error("truncation appeared successful")
			}
		})
	}
}

func TestStreamingValidation(t *testing.T) {
	for _, rule := range []string{"proxy", "flow", "idempotency", "trigger", "body", "global limit", "local limit", "tags", "action"} {
		cfg := streamingConfig(t, "http://example.invalid")
		e := &cfg.Api.Endpoints[0]
		a := cfg.Actions[0]
		switch rule {
		case "proxy":
			e.IsProxy = false
		case "flow":
			e.FlowActionID = []string{"send"}
		case "idempotency":
			e.IdempId = "idem"
		case "trigger":
			a.Trigger = new(trigger_settings.TriggerSetting)
		case "body":
			a.Body = new(action_settings.BodyActionSettings)
		case "global limit":
			cfg.Service.HTTP = &service_settings.HTTPSettings{BodyLimits: service_settings.BodyLimits{MaxResponseBodySize: 10}}
		case "local limit":
			e.HTTP = &service_settings.BodyLimits{MaxResponseBodySize: 10}
		case "tags":
			cfg.Service.Otel = &otel_settings.OtelSettings{TraceTags: map[string]string{"order": "{{id}}"}}
		case "action":
			e.ActionID = "missing"
		}
		if cfg.ValidateStreaming().IsSuccess() {
			t.Errorf("accepted %s", rule)
		}
		e.StreamResponse = false
		if cfg.ValidateStreaming().HasError() {
			t.Errorf("affected legacy %s", rule)
		}
	}
}
