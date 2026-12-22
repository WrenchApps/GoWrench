package integration_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"testing"

	"wrench/app"
	"wrench/app/cross_validation"
	"wrench/app/handlers"
	settings "wrench/app/manifest/application_settings"
	"wrench/app/startup"
)

// The router and validation read package globals. Keep these tests serial.
func loadExample(t testing.TB, name string) *settings.ApplicationSettings {
	t.Helper()
	path := "../../docs/examples/" + name + ".yaml"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := settings.ParseMapToApplicationSetting(map[string][]byte{path: data})
	if err != nil {
		t.Fatal(err)
	}
	return install(t, cfg)
}

func install(t testing.TB, cfg *settings.ApplicationSettings) *settings.ApplicationSettings {
	t.Helper()
	previous, chain, duration := settings.ApplicationSettingsStatic, handlers.ChainStatic, app.HttpServerDuration
	client := app.HttpClientDurantion
	t.Cleanup(func() {
		app.HttpClientDurantion = client
		settings.ApplicationSettingsStatic, handlers.ChainStatic, app.HttpServerDuration = previous, chain, duration
	})
	settings.ApplicationSettingsStatic = cfg
	handlers.ChainStatic = new(handlers.Chain)
	var err error
	app.HttpClientDurantion, err = app.Meter.Float64Histogram("gowrench_http_client_duration_ms")
	if err != nil {
		t.Fatal(err)
	}
	app.HttpServerDuration, err = app.Meter.Float64Histogram("gowrench_http_server_duration_ms")
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func router(t testing.TB, cfg *settings.ApplicationSettings) http.Handler {
	t.Helper()
	result := cfg.Valid()
	result.Append(cross_validation.Valid())
	if result.HasError() {
		t.Fatal(result.GetErrors())
	}
	return handlers.CaseInsensitiveMux(startup.LoadApplicationSettings(context.Background(), cfg))
}

func TestDocumentedResponses(t *testing.T) {
	for _, tc := range []struct {
		name, example, path, flow string
		reverse                   bool
	}{
		{"single", "hello", "/hello", "", false},
		{"ordered", "flow", "/hello", "complete", false},
		{"reversed", "flow", "/hello", "", true},
		{"uppercase", "flow", "/HELLO", "complete", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := loadExample(t, tc.example)
			if tc.reverse {
				slices.Reverse(cfg.Api.Endpoints[0].FlowActionID)
			}
			w := httptest.NewRecorder()
			router(t, cfg).ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
			res := w.Result()
			defer res.Body.Close()
			if res.StatusCode != 200 {
				t.Errorf("status = %d, want 200", res.StatusCode)
			}
			if got := res.Header.Get("Content-Type"); got != "application/json" {
				t.Errorf("content type = %q, want application/json", got)
			}
			if got := res.Header.Get("X-Flow"); got != tc.flow || (len(res.Header.Values("X-Flow")) > 0) != (tc.flow != "") {
				t.Errorf("X-Flow = %q, want %q", got, tc.flow)
			}
			var got any
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, map[string]any{"message": "Hello, GoWrench!"}) {
				t.Errorf("unexpected greeting: %s", w.Body)
			}
		})
	}
}

func TestRoutingErrors(t *testing.T) {
	h := router(t, loadExample(t, "hello"))
	for _, tc := range []struct {
		method, path string
		status       int
	}{{"POST", "/hello", 405}, {"GET", "/missing", 404}} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code != tc.status {
				t.Errorf("status = %d, want %d", w.Code, tc.status)
			}
		})
	}
}

func TestUnknownAction(t *testing.T) {
	cfg := loadExample(t, "hello")
	if result := cfg.Valid(); result.HasError() {
		t.Fatal(result.GetErrors())
	}
	cfg.Api.Endpoints[0].ActionID = "unknown"
	if cfg.Valid().IsSuccess() {
		t.Fatal("accepted unknown action")
	}
}
