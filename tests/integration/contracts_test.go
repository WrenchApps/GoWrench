package integration_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestMathFailureBeforeAction(t *testing.T) {
	var calls atomic.Int32
	dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusCreated)
	}))
	defer dest.Close()
	cfg := parse(t, fmt.Sprintf(`service: {name: costs, version: "1"}
api:
  endpoints: [{route: /costs, method: post, actionId: send}]
actions:
  - id: send
    type: httpRequest
    http: {request: {method: post, url: "%s"}}
    trigger: {before: {contractMapId: scale}}
contract:
  maps:
    - id: scale
      sequence: [math, rename]
      math: ["total*2"]
      rename: ["total:cost"]`, dest.URL))
	h := router(t, install(t, cfg))
	for _, tc := range []struct {
		body   string
		status int
		calls  int32
	}{
		{`{"total":false}`, 500, 0},
		{`{"total":3}`, 201, 1},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/costs", strings.NewReader(tc.body)))
		if w.Code != tc.status || calls.Load() != tc.calls {
			t.Fatalf("response %d %q, calls %d", w.Code, w.Body.String(), calls.Load())
		}
	}
}

func TestContractSequence(t *testing.T) {
	const manifest = `service: {name: mappings, version: "1"}
api:
  endpoints: [{route: /map, method: post, actionId: echo}]
actions:
  - id: echo
    type: httpRequestMock
    http: {mock: {mirrorBody: true, statusCode: 200}}
    trigger: {after: {contractMapId: output}}
contract:
  maps:
    - id: output
      sequence: [rename, duplicate, remove, new, parse, format, math, concatenate]
      rename: ["old:label"]
      duplicate: ["label:original"]
      remove: [private]
      new: ["source:fixture"]
      parse: {toArray: ["tag:tags"]}
      format: {date: ["day:dd/MM/yyyy"]}
      math: ["cost.total*2"]
      concatenate: ["label:-ok"]`
	const input = `{"old":"A","private":true,"tag":"x","day":"2025-02-01T00:00:00Z","cost":{"total":3},"empty":null,"flag":false}`
	const want = `{"label":"A-ok","original":"A","source":"fixture","tags":["x"],"day":"01/02/2025","cost":{"total":6},"empty":null,"flag":false}`
	const mathError = "Failed to apply math operations."
	missing := strings.Replace(input, "total", "other", 1)
	wrong := strings.Replace(input, ":3", ":true", 1)
	for _, mode := range []string{"sequence", "default"} {
		t.Run(mode, func(t *testing.T) {
			cfg := parse(t, manifest)
			if mode == "default" {
				cfg.Contract.Maps[0].Sequence = nil
			}
			h := router(t, install(t, cfg))
			for _, tc := range []struct {
				name, in, out string
				code          int
			}{
				{"object", input, want, 200},
				{"array", "[" + input + "," + input + "]", "[" + want + "," + want + "]", 200},
				{"invalid date", strings.Replace(input, "2025-02-01T00:00:00Z", "bad", 1), "Failed to format values.", 500},
				{"missing number", missing, mathError, 500},
				{"wrong type", wrong, mathError, 500},
				{"null number", strings.Replace(input, ":3", ":null", 1), mathError, 500},
				{"invalid middle item", "[" + input + "," + wrong + "," + input + "]", mathError, 500},
			} {
				t.Run(tc.name, func(t *testing.T) {
					w := httptest.NewRecorder()
					r := httptest.NewRequest("POST", "/map", strings.NewReader(tc.in))
					h.ServeHTTP(w, r)
					if w.Code != tc.code {
						t.Fatalf("got %d %s want %d", w.Code, w.Body, tc.code)
					}
					if tc.code == 500 {
						if w.Header().Get("Content-Type") != "text/plain" || w.Body.String() != tc.out {
							t.Errorf("unexpected error response: %v %q", w.Header(), w.Body.String())
						}
					} else {
						var got, expected any
						if json.Unmarshal(w.Body.Bytes(), &got) != nil || json.Unmarshal([]byte(tc.out), &expected) != nil || !reflect.DeepEqual(got, expected) {
							t.Errorf("got %s want %s", w.Body, tc.out)
						}
					}
				})
			}
		})
	}
}
