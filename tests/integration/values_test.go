package integration_test

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMappedValues(t *testing.T) {
	for _, tc := range []struct{ name, op, rule, input, want string }{
		{"decimal", "math", `["cost.total*3"]`, `{"cost":{"total":0.1}}`, `{"cost":{"total":0.3}}`},
		{"large integer", "math", `["cost.total*1"]`, `{"cost":{"total":9007199254740993}}`, `{"cost":{"total":9007199254740993}}`},
		{"array", "math", `["cost.total*-3"]`, `[{"cost":{"total":"0.1"}},{"cost":{"total":1e-2}}]`, `[{"cost":{"total":-0.3}},{"cost":{"total":-0.03}}]`},
		{"chain", "math", `["x/3","x*3"]`, `{"x":1,"id":9007199254740993}`, `{"id":9007199254740993,"x":1}`},
		{"division", "math", `["x/3"]`, `{"x":2}`, `{"x":0.6666666666666667}`},
		{"zero", "math", `["x/0"]`, `{"x":1}`, ""},
		{"exponent bound", "math", `["x*1"]`, `{"x":"1e999999999"}`, ""},
		{"leap", "format", `{date: ["day:dd/MM/yyyy"]}`, `{"day":"2024-02-29T23:30:00Z"}`, `{"day":"29/02/2024"}`},
		{"east", "format", `{date: ["day:dd/MM/yyyy"]}`, `{"day":"2024-03-01T00:15:00+02:00"}`, `{"day":"29/02/2024"}`},
		{"west", "format", `{date: ["day:dd/MM/yyyy"]}`, `{"day":"2024-02-29T23:30:00-03:00"}`, `{"day":"01/03/2024"}`},
		{"year", "parse", `{toDate: ["day"]}`, `{"day":"2025-01-01T01:15:00.123+05:30"}`, `{"day":"2024-12-31T19:45:00.123Z"}`},
		{"legacy", "format", `{date: ["day:dd/MM/yyyy"]}`, `{"day":"31-12-2024"}`, `{"day":"31/12/2024"}`},
		{"local", "format", `{date: ["day:dd/MM/yyyy"]}`, `{"day":"2024-12-31T23:30:00"}`, `{"day":"31/12/2024"}`},
		{"invalid offset", "format", `{date: ["day:dd/MM/yyyy"]}`, `{"day":"2024-03-01T00:15:00+01:60"}`, ""},
		{"invalid date", "format", `{date: ["day:dd/MM/yyyy"]}`, `{"day":"2023-02-29T00:15:00+02:00"}`, ""},
		{"unicode", "concatenate", `["label:-ok"]`, `{"label":"ação é 東京 🚀"}`, `{"label":"ação é 東京 🚀-ok"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := parse(t, fmt.Sprintf(`service: {name: values, version: "1"}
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
      sequence: [%s]
      %s: %s`, tc.op, tc.op, tc.rule))
			w := httptest.NewRecorder()
			router(t, install(t, cfg)).ServeHTTP(w, httptest.NewRequest("POST", "/map", strings.NewReader(tc.input)))
			// Preserve numeric spelling instead of rounding both sides through float64.
			if tc.want == "" {
				message := "Failed to format values."
				if tc.op == "math" {
					message = "Failed to apply math operations."
				}
				if w.Code != 500 || !strings.Contains(w.Body.String(), message) {
					t.Errorf("got %d %s", w.Code, w.Body.String())
				}
				return
			}
			var got any
			d := json.NewDecoder(w.Body)
			d.UseNumber()
			if err := d.Decode(&got); err != nil {
				t.Fatal(err)
			}
			b, err := json.Marshal(got)
			if err != nil || w.Code != 200 || string(b) != tc.want {
				t.Errorf("status %d body %s err %v want %s", w.Code, b, err, tc.want)
			}
		})
	}
}
