package integration_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	settings "wrench/app/manifest/application_settings"
)

func TestDocsDecisions(t *testing.T) {
	h := router(t, loadExample(t, "decisions"))
	for _, tc := range []struct{ method, path, input, channel, want, header string }{
		{"POST", "/shipping", `{"express":true}`, "", "express", "complete"},
		{"POST", "/shipping", `{"express":false}`, "", "standard", "complete"},
		{"POST", "/shipping", `{}`, "", "standard", "complete"},
		{"GET", "/channel", "", "app", "express", ""},
		{"GET", "/channel", "", "store", "pickup", ""},
		{"GET", "/channel", "", "other", "standard", ""},
		{"GET", "/channel", "", "", "standard", ""},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.input))
		r.Header.Set("Content-Type", "application/json")
		if tc.channel != "" {
			r.Header.Set("X-Channel", tc.channel)
		}
		h.ServeHTTP(w, r)
		if w.Code != 200 || w.Body.String() != tc.want || w.Header().Get("X-Flow") != tc.header {
			t.Errorf("%+v got %d %q %v", tc, w.Code, w.Body, w.Header())
		}
	}
}

func TestConditionalEffects(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(201)
		fmt.Fprint(w, `{"result":"created"}`)
	}))
	defer server.Close()
	cfg := parse(t, fmt.Sprintf(`service: {name: order, version: "1"}
api:
  endpoints:
    - route: /order
      method: post
      flow:
        - if: "{{count}}"
          equals: "0"
          then: [create, mark]
        - switch: "{{result}}"
          cases: {CREATED: [ok]}
          default: [skip]
actions:
  - id: create
    type: httpRequest
    http: {request: {method: post, url: "%s"}}
  - id: mark
    type: httpRequestMock
    trigger: {before: {contractMapId: uppercase}}
    http: {mock: {mirrorBody: true, statusCode: 200}}
  - id: ok
    type: httpRequestMock
    http: {mock: {statusCode: 201, body: "sent"}}
  - id: skip
    type: httpRequestMock
    http: {mock: {statusCode: 200, body: "skipped"}}
contract:
  maps:
    - id: uppercase
      operations: [{op: uppercase, field: result}]`, server.URL))
	install(t, cfg)
	if result := cfg.Valid(); result.HasError() {
		t.Fatal(result.GetErrors())
	}
	h := router(t, cfg)
	for _, tc := range []struct {
		input  string
		want   string
		status int
		calls  int32
	}{
		{`{"count":null}`, "skipped", 200, 0}, {`{"count":0}`, "sent", 201, 1}, {`{"count":1}`, "skipped", 200, 1},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/order", strings.NewReader(tc.input)))
		if w.Code != tc.status || w.Body.String() != tc.want || calls.Load() != tc.calls {
			t.Fatalf("got %d %s calls %d", w.Code, w.Body, calls.Load())
		}
	}
}

func TestConditionalValidation(t *testing.T) {

	for _, fields := range []string{
		`flow: []`, `actionId: a, flow: [{actionId: a}]`, `flowActionId: [a], flow: [{actionId: a}]`,
		`isProxy: true, flow: [{actionId: a}]`, `streamResponse: true, flow: [{actionId: a}]`,
		`flow: [{if: "true", then: [a]}]`, `flow: [{if: "{{flag}}", then: []}]`,
		`flow: [{if: "{{flag}}", then: [a], else: [missing]}]`, `flow: [{actionId: missing}]`,
		`flow: [{switch: "{{flag}}", cases: {a: []}}]`, `flow: [{switch: "{{flag}}", cases: {a: [unknown]}}]`,
		`flow: [{if: "{{flag}}", then: [a], cases: {x: [a]}}]`,
		`flow: [{actionId: a, when: "{{bad}}"}]`,
	} {
		cfg, err := settings.ParseToApplicationSetting([]byte("api:\n  endpoints: [{route: /test, method: post, " + fields + "}]\nactions: [{id: a}]"))
		if err == nil && cfg.ValidateFlows().IsSuccess() {
			t.Errorf("accepted %s", fields)
		}
	}
}
