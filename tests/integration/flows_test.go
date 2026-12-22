package integration_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	settings "wrench/app/manifest/application_settings"
	"wrench/app/startup"
)

func parse(t *testing.T, manifest string) *settings.ApplicationSettings {
	t.Helper()
	cfg, err := settings.ParseToApplicationSetting([]byte(manifest))
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestManifestMerge(t *testing.T) {
	t.Setenv("GOWRENCH_FIXTURE_NAME", "merged")
	files := startup.EnvInterpolation(map[string][]byte{
		"api": []byte(`service: {name: "{{GOWRENCH_FIXTURE_NAME}}", version: "1"}
api:
  endpoints: [{route: /merged, method: get, actionId: respond}]`),
		"actions": []byte(`actions:
  - id: respond
    type: httpRequestMock
    http:
      mock: {statusCode: 201, body: "merged", contentType: text/plain}`),
	})
	for _, order := range [][]string{{"api", "actions"}, {"actions", "api"}} {
		t.Run(order[0]+" first", func(t *testing.T) {
			cfg := new(settings.ApplicationSettings)
			for _, key := range order {
				if err := cfg.Merge(parse(t, string(files[key]))); err != nil {
					t.Fatal(err)
				}
			}
			if cfg.Service.Name != "merged" {
				t.Fatalf("service name = %q", cfg.Service.Name)
			}
			w := httptest.NewRecorder()
			router(t, install(t, cfg)).ServeHTTP(w, httptest.NewRequest("GET", "/merged", nil))
			if w.Code != 201 || w.Body.String() != "merged" {
				t.Fatalf("got %d %s", w.Code, w.Body)
			}
		})
	}
	t.Run("duplicate service", func(t *testing.T) {
		files["duplicate"] = files["api"]
		if _, err := settings.ParseMapToApplicationSetting(files); err == nil || !strings.Contains(err.Error(), "service") {
			t.Fatalf("expected service conflict, got %v", err)
		}
	})
}

func TestContractMap(t *testing.T) {
	cfg := parse(t, `service: {name: mapping, version: "1"}
api:
  endpoints: [{route: /map, method: post, actionId: echo}]
actions:
  - id: echo
    type: httpRequestMock
    trigger:
      after: {contractMapId: public}
    http:
      mock: {statusCode: 200, mirrorBody: true, contentType: application/json}
contract:
  maps:
    - id: public
      sequence: [rename, remove]
      rename: ["name:label"]
      remove: [internal]`)
	h := router(t, install(t, cfg))
	for _, tc := range []struct{ name, input, want string }{
		{"object", `{"name":"A","internal":1,"active":false}`, `{"label":"A","active":false}`},
		{"array", `[{"name":"A","internal":1},{"name":"B","internal":2}]`, `[{"label":"A"},{"label":"B"}]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", "/map", strings.NewReader(tc.input)))
			var got, want any
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
				t.Fatal(err)
			}
			if w.Code != 200 || !reflect.DeepEqual(got, want) {
				t.Errorf("got %d %s, want 200 %s", w.Code, w.Body, tc.want)
			}
		})
	}
}

func TestUpstream(t *testing.T) {
	for _, tc := range []struct {
		name, endpoint, request, path, method, target string
		status                                        int
	}{
		{"request", "method: post", `method: put, url: "%s/items/{{id}}"`, "/api", "PUT", "/items/42", 201},
		{"proxy", "isProxy: true", "url: %s", "/api/items/42?q=ok", "POST", "/items/42?q=ok", 202},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const payload = `{"id":"42"}`
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				body, err := io.ReadAll(r.Body)
				if err != nil || string(body) != payload || r.Method != tc.method || r.RequestURI != tc.target || r.Header.Get("Trace") != "abc" {
					t.Errorf("upstream got %s %s trace=%q body=%s err=%v", r.Method, r.RequestURI, r.Header.Get("Trace"), body, err)
				}
				w.Header().Set("X-Source", "upstream")
				w.WriteHeader(tc.status)
				fmt.Fprint(w, `{"accepted":true}`)
			}))
			defer server.Close()
			request := fmt.Sprintf(tc.request, server.URL)
			cfg := parse(t, fmt.Sprintf(`service: {name: client, version: "1"}
api:
  endpoints: [{route: /api, %s, actionId: call}]
actions:
  - id: call
    type: httpRequest
    http:
      request: {%s}
      response: {mapResponseHeaders: ["X-Source:X-Result"]}`, tc.endpoint, request))
			r := httptest.NewRequest("POST", tc.path, strings.NewReader(payload))
			r.Header.Set("X-GoWrench-Trace", "abc")
			w := httptest.NewRecorder()
			router(t, install(t, cfg)).ServeHTTP(w, r)
			if calls.Load() != 1 || w.Code != tc.status || w.Header().Get("X-Result") != "upstream" || w.Body.String() != `{"accepted":true}` {
				t.Errorf("calls=%d status=%d headers=%v body=%s", calls.Load(), w.Code, w.Header(), w.Body)
			}
		})
	}
}

func TestRecovery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503); fmt.Fprint(w, "offline") }))
	defer server.Close()
	for _, tc := range []struct {
		recover bool
		status  int
		body    string
	}{{false, 503, "offline"}, {true, 202, "queued"}} {
		t.Run(tc.body, func(t *testing.T) {
			cfg := parse(t, fmt.Sprintf(`service: {name: flow, version: "1"}
api:
  endpoints: [{route: /flow, method: get, flowActionId: [call, fallback]}]
actions:
  - id: call
    type: httpRequest
    http:
      request: {url: "%s", method: get}
  - id: fallback
    type: httpRequestMock
    runEvenIfFlowHasError: %t
    http:
      mock: {statusCode: 202, body: queued, contentType: text/plain}`, server.URL, tc.recover))
			w := httptest.NewRecorder()
			router(t, install(t, cfg)).ServeHTTP(w, httptest.NewRequest("GET", "/flow", nil))
			if w.Code != tc.status || w.Body.String() != tc.body {
				t.Fatalf("got %d %s, want %d %s", w.Code, w.Body, tc.status, tc.body)
			}
		})
	}
}
