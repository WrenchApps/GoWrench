package startup

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"sync"
	"testing"
	"wrench/app/handlers"
	settings "wrench/app/manifest/application_settings"
	"wrench/app/startup/connections"
)

func TestHealthStartup(t *testing.T) {
	oldCfg, oldChain, oldErrors := settings.ApplicationSettingsStatic, handlers.ChainStatic, connections.ErrorLoadConnections
	t.Cleanup(func() {
		settings.ApplicationSettingsStatic, handlers.ChainStatic, connections.ErrorLoadConnections = oldCfg, oldChain, oldErrors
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
			t.Error(err)
			return
		}
		if w.Header().Get("Content-Type") != "application/json" || w.Code != want || got.Status != state || (len(got.Errors) > 0) != (want == 500) {
			t.Errorf("got %d %v want %d %s", w.Code, got, want, state)
		}
	}
	t.Run("concurrent probes", func(t *testing.T) {
		var wg sync.WaitGroup
		for range 16 {
			wg.Add(1)
			go func() { defer wg.Done(); check(t, 200, "healthy") }()
		}
		wg.Wait()
	})
	t.Run("invalid service", func(t *testing.T) {
		name := cfg.Service.Name
		cfg.Service.Name = ""
		check(t, 500, "unhealthy")
		cfg.Service.Name = name
		check(t, 200, "healthy")
	})
	t.Run("dependency recovery", func(t *testing.T) {
		check(t, 200, "healthy")
		connections.ErrorLoadConnections = []error{errors.New("fixture offline")}
		check(t, 500, "unhealthy")
		connections.ErrorLoadConnections = nil
		check(t, 200, "healthy")
	})
}
