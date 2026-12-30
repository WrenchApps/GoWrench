package integration_test

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	settings "wrench/app/manifest/application_settings"
	"wrench/app/manifest/security"
)

func TestDocsSecuritySchemas(t *testing.T) {
	cfg := loadExample(t, "security-schemas")
	if err := cfg.PrepareSecurity(); err != nil {
		t.Fatal(err)
	}
	h := router(t, cfg)
	for _, tc := range []struct {
		body   string
		status int
		field  string
	}{
		{`{"amount":12,"customer":{"email":"user@example.org"}}`, 200, ""},
		{`{"amount":0,"customer":{"email":"user@example.org"}}`, 400, "/amount"},
		{`{"amount":9,"customer":{"email":"private"}}`, 400, "/customer/email"},
		{`{"amount":9}`, 400, "/customer"},
		{`{`, 400, ""},
		{strings.Repeat(" ", 65537), 413, ""},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/orders", strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatalf("status = %d, want %d, body %s", w.Code, tc.status, w.Body)
		}
		if tc.status == 200 && w.Body.String() != `{"accepted":true}` {
			t.Fatalf("unexpected response %s", w.Body)
		}
		if tc.status == 400 {
			var result struct {
				Message string                `json:"message"`
				Errors  []security.FieldError `json:"errors"`
			}
			if w.Header().Get("Content-Type") != "application/json" || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Message != "Request validation failed" || len(result.Errors) != 1 || result.Errors[0].Field != tc.field || strings.Contains(w.Body.String(), "private") {
				t.Fatalf("unexpected validation response %s", w.Body)
			}
		}
	}
}

func TestSecuritySchemaMerge(t *testing.T) {
	route := `
service: {name: sample, version: "1"}
schemas:
  - {id: order, schemaId: price}
api:
  endpoints:
    - {route: /checked, method: post, schemaId: order, actionId: ok}
    - {route: /legacy, method: post, actionId: ok}
actions:
  - id: ok
    type: httpRequestMock
    http:
      mock: {statusCode: 200, contentType: text/plain, body: ok}
`
	prices := `schemas: [{id: price, type: number, minimum: 1}]`
	for _, parts := range [][]string{{route, prices}, {prices, route}} {
		cfg := new(settings.ApplicationSettings)
		for _, part := range parts {
			fragment, err := settings.ParseToApplicationSetting([]byte(part))
			if err != nil {
				t.Fatal(err)
			}
			if err := cfg.Merge(fragment); err != nil {
				t.Fatal(err)
			}
		}
		h := router(t, install(t, cfg))
		for path, want := range map[string]int{"/checked": 400, "/legacy": 200} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", path, strings.NewReader("0")))
			if w.Code != want {
				t.Fatalf("%s: got %d, want %d", path, w.Code, want)
			}
		}
		cfg.Api.Endpoints[0].SchemaID = "absent"
		if err := cfg.PrepareSecurity(); err == nil || !strings.Contains(err.Error(), "absent") {
			t.Fatalf("unknown schemaId: %v", err)
		}
	}
}
