package integration_test

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"wrench/app/manifest/contract_settings/maps"
)

func TestMath(t *testing.T) {
	for _, tc := range []struct {
		name, ops string
		want      float64
	}{
		{"add first", "budget.value+2, budget.value*3", 36},
		{"multiply first", "budget.value*3, budget.value+2", 32},
		{"subtract and divide", "budget.value-3, budget.value/2", 3.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := parse(t, fmt.Sprintf(`service: {name: math, version: "1"}
api:
  endpoints: [{route: /math, method: post, actionId: echo}]
actions:
  - id: echo
    type: httpRequestMock
    trigger:
      before: {contractMapId: scale}
    http:
      mock: {statusCode: 200, mirrorBody: true, contentType: application/json}
contract:
  maps:
    - id: scale
      sequence: [math, rename]
      math: [%s]
      rename: ["label:name"]`, tc.ops))
			w := httptest.NewRecorder()
			router(t, install(t, cfg)).ServeHTTP(w, httptest.NewRequest("POST", "/math", strings.NewReader(`{"label":"order","budget":{"value":10,"unit":"USD"}}`)))
			var got struct {
				Name   string
				Budget struct {
					Value float64
					Unit  string
				}
			}
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if w.Code != 200 || got.Name != "order" || got.Budget.Value != tc.want || got.Budget.Unit != "USD" {
				t.Fatalf("got %d %s, want value %v", w.Code, w.Body, tc.want)
			}
		})
	}
	t.Run("invalid expression", func(t *testing.T) {
		for _, expr := range []string{"budget.value + 2", "budget.value*abc"} {
			if (maps.MathSettings{expr}).Valid().IsSuccess() {
				t.Errorf("accepted %q", expr)
			}
		}
	})
}
