package integration_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"gopkg.in/yaml.v3"
	"wrench/app/manifest/contract_settings/maps"
)

func TestContractValidation(t *testing.T) {
	for _, line := range []string{
		"sequence: [rename, rename]\nrename: [\"a:b\"]\nremove: [private]",
		"sequence: [duplicate]\nremove: [private]",
		"sequence: []",
		"sequence: [remove]\nremove: []",
		"sequence: [remove]\nremove: [x]\nnew: [\"a:b\"]",
		"parse: {whenEquals: [\"{{a.yes}}\"]}",
		"operations: []",
		"operations: [{op: trim, field: name}]\nremove: [x]",
		"operations: [{op: trim, field: name}]\nsequence: []",
		"operations: [{op: trim, field: name, whenStatus: 99}]",
		"operations: [{op: trim, field: name, whnStatus: 200}]",
		"operations: [{op: convert, field: a, value: bad}]",
		"operations: [{op: replace, field: a}]",
		"operations: [{op: select, fields: []}]",
		"operations: [{op: unknown, field: a}]",
		"operations: [{op: math, field: a, value: \"bc*2\"}]",
	} {
		var m maps.ContractMapSetting
		if err := yaml.Unmarshal([]byte("id: example\n"+line), &m); err == nil && m.Valid().IsSuccess() {
			t.Errorf("unexpectedly valid: %s", line)
		}
	}
}

func TestDocsOperations(t *testing.T) {
	h := router(t, loadExample(t, "operations"))
	for _, tc := range []struct{ in, out string }{
		{`{"code":" a1 ","items":[{"price":"0.10"},{"price":"0.20"}],"private":1}`, `{"average":0.15,"count":2,"reference":"A1","total":0.3}`},
		{`[{"code":"é","items":[]}]`, `[{"average":null,"count":0,"reference":"É","total":0}]`},
		{`{"code":"a","items":[{"price":"9007199254740993.01"}]}`, `{"average":9007199254740993.01,"count":1,"reference":"A","total":9007199254740993.01}`},
	} {
		r := httptest.NewRequest("POST", "/summary", strings.NewReader(tc.in))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 || w.Body.String() != tc.out {
			t.Errorf("got %d %s, want %s", w.Code, w.Body, tc.out)
		}
	}
}

func TestContractOperations(t *testing.T) {
	const base = `service: {name: contracts, version: "1"}
api:
  endpoints: [{route: /map, method: post, actionId: echo}]
actions:
  - id: echo
    type: httpRequestMock
    http: {mock: {mirrorBody: true, statusCode: 200}}
    trigger: {after: {contractMapId: test}}
contract:
  maps:
    - id: test
      `
	const bad = "Failed to apply contract map."
	const legacy = "rename: [\"old:id\"]\n      new: [\"copy:{{id}}\"]"
	for _, tc := range []struct{ name, steps, in, out string }{
		{"legacy input", legacy, `{"old":"a"}`, `{"copy":null,"id":"a"}`},
		{"short when equals", `parse: {whenEquals: ["{{state.open:active}}"]}`, `{"state":"open"}`, `{"state":"active"}`},
		{"legacy when equals", `parse: {whenEquals: ["{{bodyContext.state.open:active}}"]}`, `{"state":"open"}`, `{"state":"active"}`},
		{"legacy sequence cleanup", `sequence: [rename, remove]
      rename: ["old:id"]
      remove: [private]`, `{"old":"a","private":true}`, `{"id":"a"}`},
		{"nested write after null map", `sequence: [parse, new]
      parse: {toMap: [obj]}
      new: ["obj.key:value"]`, `{"obj":"null"}`, `{"obj":{"key":"value"}}`},
		{"fallback types", `operations:
        - {op: new, field: value, value: "{{item.missing}}???{{current.flag}}???guest"}
        - {op: new, field: number, value: "{{input.zero}}??other"}`, `{"flag":false,"zero":0}`, `{"flag":false,"number":0,"value":false,"zero":0}`},
		{"legacy null", legacy, `[{"old":"a"},null]`, bad},
		{"scalar", legacy, `true`, bad},
		{"invalid JSON", legacy, `{}{}`, bad},
		{"contexts", `operations:
        - {op: rename, field: old, to: id}
        - {op: uppercase, field: id}
        - {op: new, field: original, value: "{{input.old}}"}
        - {op: new, field: copy, value: "{{current.id}}"}
        - {op: new, field: code, each: order.items, value: "{{item.name}}???{{current.id}}"}
        - {op: select, each: order.items, fields: [code]}
        - {op: remove, fields: [id], whenStatus: 404}`,
			` [{"old":"a","order":{"items":[{"name":"foo","extra":42},{}]}},{"old":"b","order":{"items":[]}}] `,
			`[{"copy":"A","id":"A","order":{"items":[{"code":"foo"},{"code":"A"}]},"original":"a"},{"copy":"B","id":"B","order":{"items":[]},"original":"b"}]`},
		{"repeated", `operations:
        - {op: trim, field: name}
        - {op: lowercase, field: name}
        - {op: replace, field: name, find: "xx", value: "ok"}
        - {op: replace, field: name, find: "!", value: ""}
        - {op: duplicate, field: name, to: nested.label}
        - {op: concatenate, field: name, value: "{{current.name}}"}
        - {op: remove, fields: [private]}`, `{"name":" ÁXX! ","private":1}`, `{"name":"áokáok","nested":{"label":"áok"}}`},
		{"scalars", `operations:
        - {op: convert, field: a, value: integer}
        - {op: convert, field: b, value: boolean}
        - {op: convert, field: c, value: string}
        - {op: math, field: a, value: "*2"}
        - {op: format, field: d, value: "dd/MM/yyyy"}`, `{"a":"4","b":"false","c":0,"d":"2025-02-01T00:00:00Z"}`, `{"a":8,"b":false,"c":"0","d":"01/02/2025"}`},
		{"average", `operations: [{op: avg, field: list, to: mean}]`, `{"list":[0,0,1]}`, `{"list":[0,0,1],"mean":0.3333333333333333}`},
		{"invalid average", `operations: [{op: avg, field: list, to: mean}]`, `{"list":[1,false]}`, bad},
		{"nested null", `operations: [{op: trim, each: list, field: name}]`, `{"list":[{"name":" a "},null]}`, bad},
		{"missing", `operations: [{op: trim, field: name}]`, `{}`, bad},
		{"wrong type", `operations: [{op: trim, field: name}]`, `{"name":1}`, bad},
		{"partial", `operations: [{op: convert, field: id, value: integer}]`, `[{"id":"1"},{"id":"private"},{"id":"2"}]`, bad},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := install(t, parse(t, base+tc.steps))
			if result := cfg.Valid(); result.HasError() {
				t.Fatal(result.GetErrors())
			}
			h := router(t, cfg)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", "/map", strings.NewReader(tc.in)))
			want := 200
			if tc.out == bad {
				want = 500
				if w.Header().Get("Content-Type") != "text/plain" {
					t.Error(w.Header())
				}
			}
			if w.Code != want || w.Body.String() != tc.out {
				t.Errorf("got %d %s want %d %s", w.Code, w.Body, want, tc.out)
			}
		})
	}
}

func TestContractBeforeUpstream(t *testing.T) {
	var calls atomic.Int32
	dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		payload, err := io.ReadAll(r.Body)
		if err != nil || string(payload) != `{"public":1}` {
			t.Errorf("unexpected upstream payload %s: %v", payload, err)
		}
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{"result":"ok"}`))
	}))
	defer dest.Close()
	cfg := parse(t, fmt.Sprintf(`service: {name: contracts, version: "1"}
api:
  endpoints: [{route: /map, method: post, actionId: send}]
actions:
  - id: send
    type: httpRequest
    http: {request: {method: post, url: "%s"}}
    trigger:
      before: {contractMapId: in}
      after: {contractMapId: out}
contract:
  maps:
    - id: in
      operations:
        - {op: convert, field: public, value: integer}
        - {op: select, fields: [public]}
    - id: out
      operations:
        - {op: uppercase, field: result, whenStatus: 201}`, dest.URL))
	h := router(t, install(t, cfg))
	for _, tc := range []struct {
		input  string
		status int
		body   string
		calls  int32
	}{
		{`[{"public":"1"},{"public":"bad"}]`, 500, "Failed to apply contract map.", 0},
		{`{"public":"1","private":"hidden"}`, 201, `{"result":"OK"}`, 1},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/map", strings.NewReader(tc.input))
		r.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(w, r)
		if w.Code != tc.status || w.Body.String() != tc.body || calls.Load() != tc.calls {
			t.Fatalf("got %d %q and %d calls", w.Code, w.Body, calls.Load())
		}
	}
}
