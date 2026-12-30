package integration_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	settings "wrench/app/manifest/application_settings"
)

func TestDocsComposition(t *testing.T) {
	h := router(t, loadExample(t, "composition"))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/offer", nil))
	if w.Code != 200 || w.Body.String() != `{"name":"CAFÉ","price":12.5,"units":7}` || w.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("%d %v %s", w.Code, w.Header(), w.Body)
	}
}

func TestParallelHTTP(t *testing.T) {
	var ready atomic.Int32
	release := make(chan struct{})
	upstream := func(id string) *httptest.Server {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			payload, _ := io.ReadAll(r.Body)
			if string(payload) != `{"original":true}` {
				t.Errorf("wrong input: %s", payload)
			}
			if ready.Add(1) == 2 {
				close(release)
			}
			select {
			case <-release:
			case <-time.After(3 * time.Second):
				t.Error("requests did not overlap")
				w.WriteHeader(504)
				return
			}
			w.Header().Set("X-Private", id)
			fmt.Fprintf(w, `{"id":%q}`, id)
		}))
		t.Cleanup(srv.Close)
		return srv
	}
	first, second := upstream("left"), upstream("right")
	cfg := parse(t, fmt.Sprintf(`service: {name: join, version: "1"}
api:
  endpoints:
    - route: /both
      method: post
      flow:
        - parallel: [a,b]
        - actionId: finish
actions:
  - id: a
    type: httpRequest
    body: {preserveCurrentBody: true}
    trigger: {after: {contractMapId: rename}}
    http:
      request: {method: post, url: "%s"}
      response: {mapResponseHeaders: [X-Private]}
  - id: b
    type: httpRequest
    http:
      request: {method: post, url: "%s"}
  - id: finish
    type: httpRequestMock
    trigger: {before: {contractMapId: combine}}
    http: {mock: {mirrorBody: true}}
contract:
  maps:
    - id: rename
      rename: ["id:code"]
    - id: combine
      new: ["a:{{bodyContext.actions.a.code}}","b:{{bodyContext.actions.b.id}}"]`, first.URL, second.URL))
	install(t, cfg)
	if result := cfg.Valid(); result.HasError() {
		t.Fatal(result.GetErrors())
	}
	w := httptest.NewRecorder()
	router(t, cfg).ServeHTTP(w, httptest.NewRequest("POST", "/both", strings.NewReader(`{"original":true}`)))
	if w.Code != 200 || w.Body.String() != `{"a":"left","b":"right","original":true}` || w.Header().Get("X-Private") != "" {
		t.Fatalf("%d %s %v", w.Code, w.Body, w.Header())
	}
}

func TestCompositionFailures(t *testing.T) {
	original := readDoc(t, "examples/composition.yaml")
	for _, tc := range []struct{ name, old, replacement, want string }{
		{"branch", "statusCode: 200", "statusCode: 503", "Parallel action failed."},
		{"invalid type", `"units":"7"`, `"units":"secret"`, `{"message":"Response validation failed"}`},
		{"invalid price", `"price":12.5`, `"price":-1`, `{"message":"Response validation failed"}`},
		{"validate only", "projectResponse: true", "projectResponse: false", `{"message":"Response validation failed"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := install(t, parse(t, strings.Replace(original, tc.old, tc.replacement, 1)))
			if result := cfg.Valid(); result.HasError() {
				t.Fatal(result.GetErrors())
			}
			w := httptest.NewRecorder()
			router(t, cfg).ServeHTTP(w, httptest.NewRequest("GET", "/offer", nil))
			if w.Code != 502 || w.Body.String() != tc.want {
				t.Fatalf("%d %s", w.Code, w.Body)
			}
		})
	}
}

func TestCompositionValidation(t *testing.T) {
	original := readDoc(t, "examples/composition.yaml")
	for _, sub := range [][2]string{
		{"[product, stock]", "[product, missing]"}, {"[product, stock]", "[product, product]"}, {"[product, stock]", "[product]"},
		{"[product, stock]", "[]"}, {"[product, stock]", "[product, stock]\n          actionId: stock"},
		{"responseSchemaId: offer", "responseSchemaId: unknown"}, {"responseSchemaId: offer", ""}, {"responseSchemaId: offer", "responseSchemaId: offer\n      streamResponse: true"},
		{"trim | uppercase", "trim | unknown"}, {"trim | uppercase", "trim | "},
	} {
		cfg, err := settings.ParseToApplicationSetting([]byte(strings.Replace(original, sub[0], sub[1], 1)))
		if err != nil {
			continue
		}
		install(t, cfg)
		if result := cfg.Valid(); result.IsSuccess() {
			t.Errorf("accepted %q", sub)
		}
	}
}

func TestExpressionDecision(t *testing.T) {
	raw := strings.Replace(readDoc(t, "examples/decisions.yaml"), "headers.X-Channel}}", "headers.X-Channel | trim | lowercase}}", 1)
	cfg := install(t, parse(t, raw))
	if result := cfg.Valid(); result.HasError() {
		t.Fatal(result.GetErrors())
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/channel", nil)
	req.Header.Set("X-Channel", " STORE ")
	router(t, cfg).ServeHTTP(w, req)
	if w.Body.String() != "pickup" {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}
func TestExpressionCommand(t *testing.T) {
	raw := `service: {name: demo, version: "1"}
api:
  endpoints:
    - {route: /name, method: post, actionId: normalize}
actions:
  - id: normalize
    type: funcGeneral
    func: {command: "{{bodyContext.name | trim | uppercase}}"}`
	cfg := install(t, parse(t, raw))
	if v := cfg.Valid(); v.HasError() {
		t.Fatal(v.GetErrors())
	}
	w := httptest.NewRecorder()
	router(t, cfg).ServeHTTP(w, httptest.NewRequest("POST", "/name", strings.NewReader(`{"name":" Ada "}`)))
	if w.Code != 200 || w.Body.String() != "ADA" {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	bad := install(t, parse(t, strings.Replace(raw, "uppercase", "unknown", 1)))
	if bad.Valid().IsSuccess() {
		t.Fatal("invalid command accepted")
	}
}
