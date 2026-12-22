package integration_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestPropagation(t *testing.T) {
	for _, recoverFlow := range []bool{false, true} {
		t.Run(fmt.Sprintf("recovery=%t", recoverFlow), func(t *testing.T) {
			var calls atomic.Int32
			dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/fail" {
					w.WriteHeader(503)
					io.WriteString(w, `{"error":"down"}`)
					return
				}
				calls.Add(1)
				b, err := io.ReadAll(r.Body)
				if err != nil || string(b) != `{"problem":"down"}` {
					t.Errorf("before trigger: %q %v", b, err)
				}
				w.WriteHeader(202)
				io.WriteString(w, `{"state":"queued"}`)
			}))
			defer dest.Close()
			cfg := parse(t, fmt.Sprintf(`service: {name: recovery, version: "1"}
api:
  endpoints: [{route: /call, method: post, flowActionId: [fail, recover]}]
actions:
  - id: fail
    type: httpRequest
    http: {request: {method: post, url: "%s/fail"}}
  - id: recover
    type: httpRequest
    runEvenIfFlowHasError: %t
    trigger:
      before: {contractMapId: before}
      after: {contractMapId: after}
    http: {request: {method: post, url: "%s/recover"}}
contract:
  maps:
    - {id: before, rename: ["error:problem"]}
    - {id: after, rename: ["state:result"]}`, dest.URL, recoverFlow, dest.URL))
			w := httptest.NewRecorder()
			router(t, install(t, cfg)).ServeHTTP(w, httptest.NewRequest("POST", "/call", nil))
			code, body, count := 503, `{"error":"down"}`, int32(0)
			if recoverFlow {
				code, body, count = 202, `{"result":"queued"}`, 1
			}
			if w.Code != code || w.Body.String() != body || calls.Load() != count {
				t.Errorf("got %d %s calls=%d", w.Code, w.Body, calls.Load())
			}
		})
	}
}
