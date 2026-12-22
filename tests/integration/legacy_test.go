package integration_test

import (
	"context"
	"net/http/httptest"
	"os"
	"slices"
	"testing"

	"wrench/app/startup"
)

func TestLegacy(t *testing.T) {
	// Original docs/examples/flow.yaml from 9df8b01, before explicit status was required.
	data, err := os.ReadFile("testdata/legacy-flow.yaml")
	if err != nil {
		t.Fatal(err)
	}
	cfg := install(t, parse(t, string(data)))
	if os.Getenv("GOWRENCH_STRICT_REGRESSION") == "1" {
		w := httptest.NewRecorder()
		router(t, cfg).ServeHTTP(w, httptest.NewRequest("GET", "/hello", nil))
		if w.Code != 200 || w.Header().Get("X-Flow") != "complete" || w.Body.String() != `{"message":"Hello, GoWrench!"}` {
			t.Errorf("original flow changed: %d %s %v", w.Code, w.Body, w.Header())
		}
		return
	}
	errors := cfg.Valid().GetErrors()
	if !slices.Contains(errors, "actions.http.mock.statusCode is required") {
		t.Fatalf("review legacy validation: %v", errors)
	}
	t.Run("known missing status", func(t *testing.T) {
		h := startup.LoadApplicationSettings(context.Background(), cfg)
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/hello", nil)
		defer func() {
			if got := recover(); got != "invalid WriteHeader code 0" {
				t.Fatalf("review legacy response: panic=%v status=%d", got, w.Code)
			}
		}()
		h.ServeHTTP(w, req)
	})
	t.Run("inherit previous status", func(t *testing.T) {
		cfg.Actions[0].Http.Mock.StatusCode = "201"
		cfg.Actions[1].Http.Mock.StatusCode = "{{wrenchContext.response.httpStatusCode}}"
		w := httptest.NewRecorder()
		router(t, cfg).ServeHTTP(w, httptest.NewRequest("GET", "/hello", nil))
		if w.Code != 201 || w.Header().Get("X-Flow") != "complete" || w.Body.String() != `{"message":"Hello, GoWrench!"}` {
			t.Errorf("got %d %s %v", w.Code, w.Body, w.Header())
		}
	})
}
