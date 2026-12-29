//go:build external

package external_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"wrench/app"
	"wrench/app/cross_validation"
	settings "wrench/app/manifest/application_settings"
	"wrench/app/startup"
	"wrench/app/startup/connections"
)

func serviceRouter(t *testing.T, manifest string) http.Handler {
	t.Helper()
	return completeRouter(t, []byte("service: {name: fixture, version: '1'}\n"+manifest))
}

func completeRouter(t *testing.T, data []byte) http.Handler {
	t.Helper()
	cfg, err := settings.ParseToApplicationSetting(data)
	if err != nil {
		t.Fatal(err)
	}
	settings.ApplicationSettingsStatic = cfg
	result := cfg.Valid()

	if result.HasError() {
		t.Fatal(result.GetErrors())
	}
	app.InitMetrics()
	ctx := context.Background()
	connections.LoadConnections(ctx)
	if len(connections.ErrorLoadConnections) > 0 {
		t.Fatal(connections.ErrorLoadConnections)
	}
	if cross := cross_validation.Valid(); cross.HasError() {
		t.Fatal(cross.GetErrors())
	}
	return startup.LoadApplicationSettings(ctx, cfg)
}

func post(t *testing.T, h http.Handler, path, body string, status int) string {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", path, strings.NewReader(body)))
	if w.Code != status {
		t.Fatalf("%s returned %d %s, want %d", path, w.Code, w.Body, status)
	}
	return w.Body.String()
}
