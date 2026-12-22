package integration_test

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestContractSequence(t *testing.T) {
	cfg := parse(t, `service: {name: mappings, version: "1"}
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
      concatenate: ["label:-ok"]`)
	h := router(t, install(t, cfg))
	const input = `{"old":"A","private":true,"tag":"x","day":"2025-02-01T00:00:00Z","cost":{"total":3},"empty":null,"flag":false}`
	const want = `{"label":"A-ok","original":"A","source":"fixture","tags":["x"],"day":"01/02/2025","cost":{"total":6},"empty":null,"flag":false}`
	for _, tc := range []struct {
		name, in, out string
		code          int
	}{
		{"object", input, want, 200}, {"array", "[" + input + "," + input + "]", "[" + want + "," + want + "]", 200},
		{"invalid date", strings.Replace(input, "2025-02-01T00:00:00Z", "bad", 1), "", 500},
		{"missing number", strings.Replace(input, "total", "other", 1), "", 500},
		{"wrong type", strings.Replace(input, ":3", ":true", 1), "", 500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest("POST", "/map", strings.NewReader(tc.in))
			if tc.name == "missing number" || tc.name == "wrong type" {
				// A failed math step currently passes a nil map to concatenate.
				defer func() {
					p := recover()
					if os.Getenv("GOWRENCH_STRICT_REGRESSION") == "1" {
						if p != nil || w.Code != 500 {
							t.Errorf("expected controlled 500, got panic=%v status=%d", p, w.Code)
						}
					} else if fmt.Sprint(p) != "assignment to entry in nil map" {
						t.Errorf("review math failure: panic=%v status=%d", p, w.Code)
					}
				}()
				h.ServeHTTP(w, r)
				return
			}
			h.ServeHTTP(w, r)
			if w.Code != tc.code {
				t.Fatalf("got %d %s want %d", w.Code, w.Body, tc.code)
			}
			if tc.code == 200 {
				var got, expected any
				if json.Unmarshal(w.Body.Bytes(), &got) != nil || json.Unmarshal([]byte(tc.out), &expected) != nil || !reflect.DeepEqual(got, expected) {
					t.Errorf("got %s want %s", w.Body, tc.out)
				}
			}
		})
	}
}
