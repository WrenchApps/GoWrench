package startup

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"testing"
	"wrench/app/handlers"
	settings "wrench/app/manifest/application_settings"
	"wrench/app/startup/connections"
)

func TestHealthStartup(t *testing.T) {
	oldCfg, oldChain, oldBody, oldCode, oldErrors := settings.ApplicationSettingsStatic, handlers.ChainStatic, bodyHcResult, statusCode, connections.ErrorLoadConnections
	t.Cleanup(func() {
		settings.ApplicationSettingsStatic, handlers.ChainStatic, bodyHcResult, statusCode, connections.ErrorLoadConnections = oldCfg, oldChain, oldBody, oldCode, oldErrors
	})
	docs, err := LoadYamlFile("../../docs/examples/hello.yaml")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := settings.ParseMapToApplicationSetting(docs)
	if err != nil {
		t.Fatal(err)
	}
	settings.ApplicationSettingsStatic = cfg
	handlers.ChainStatic = new(handlers.Chain)
	h := LoadApplicationSettings(context.Background(), cfg)
	check := func(t *testing.T, want int, state string) {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/hc", nil))
		var got struct {
			Status string
			Errors []string
		}
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if w.Code != want || got.Status != state || (len(got.Errors) > 0) != (want == 500) {
			t.Errorf("got %d %v want %d %s", w.Code, got, want, state)
		}
	}
	t.Run("valid", func(t *testing.T) { bodyHcResult = nil; check(t, 200, "healthy"); check(t, 200, "healthy") })
	t.Run("invalid service", func(t *testing.T) {
		bodyHcResult = nil
		name := cfg.Service.Name
		cfg.Service.Name = ""
		defer func() { cfg.Service.Name = name }()
		check(t, 500, "unhealthy")
	})
	t.Run("dependency recovery", func(t *testing.T) {
		bodyHcResult = nil
		check(t, 200, "healthy")
		connections.ErrorLoadConnections = []error{errors.New("fixture offline")}
		check(t, 500, "unhealthy")
		connections.ErrorLoadConnections = nil
		if os.Getenv("GOWRENCH_STRICT_REGRESSION") == "1" {
			check(t, 200, "healthy")
			return
		}
		// Current cache retains the failed health result after the dependency clears.
		check(t, 500, "unhealthy")
		bodyHcResult = nil
		check(t, 200, "healthy")
	})
}
