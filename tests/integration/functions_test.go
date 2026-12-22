package integration_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestFunctions(t *testing.T) {
	mac := hmac.New(sha256.New, []byte("fixture"))
	mac.Write([]byte("order"))
	for _, tc := range []struct{ name, kind, params, body, want string }{
		{"base64", "funcGeneral", `command: "{{func.base64(encode)}}"`, "\xfb\xff", "+/8="},
		{"url", "funcGeneral", `command: "{{func.base64Url(encode)}}"`, "\xfb\xff", "-_8"},
		{"clock", "funcGeneral", `command: "{{func.timestamp(milli)}}"`, "", ""},
		{"hash", "funcHash", `hash: {key: fixture, alg: SHA-256}`, "order", hex.EncodeToString(mac.Sum(nil))},
		{"vars", "funcVarContext", `vars: {number: "{{id}}"}`, `{"id":42}`, `{"number":42}`},
		{"concat", "funcStringConcatenate", `concatenate: ["id=", "{{id}}", "-", "{{wrenchContext.request.headers.X-Name}}"]`, `{"id":42}`, "id=42-demo"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := parse(t, fmt.Sprintf(`service: {name: functions, version: "1"}
api:
  endpoints: [{route: /run, method: post, actionId: run}]
actions:
  - id: run
    type: %s
    func: {%s}`, tc.kind, tc.params))
			r := httptest.NewRequest("POST", "/run", strings.NewReader(tc.body))
			r.Header.Set("X-Name", "demo")
			w := httptest.NewRecorder()
			start := time.Now().UnixMilli()
			router(t, install(t, cfg)).ServeHTTP(w, r)
			if w.Code != 200 {
				t.Fatalf("status %d", w.Code)
			}
			if tc.name == "clock" {
				ms, err := strconv.ParseInt(w.Body.String(), 10, 64)
				if err != nil || ms < start || ms > time.Now().UnixMilli() {
					t.Fatalf("bad timestamp %s", w.Body)
				}
				return
			}
			if w.Body.String() != tc.want {
				t.Fatalf("got %q want %q", w.Body.String(), tc.want)
			}
		})
	}
}
