//go:build external

package external_test

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// Run in a separate process because the rate limiter holds the first Redis client.
func TestCombinedPolicies(t *testing.T) {
	var calls atomic.Int32
	dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(201)
		fmt.Fprint(w, `{"id":"A1","private":"fixture"}`)
	}))
	defer dest.Close()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	secret := hex.EncodeToString(key)
	h := serviceRouter(t, fmt.Sprintf(`connections:
  redis: [{id: cache, addresses: ["redis:6379"], tls: false}]
idemps:
  - {id: orders, redisConnectionId: cache, key: "{{wrenchContext.request.headers.X-Order}}", ttlInSeconds: 60}
rateLimits:
  - {id: twice, redisConnectionId: cache, routeEnabled: true, requestsPerSecond: -1, requestsPerMinute: 2, burstLimit: 2}
api:
  authorization:
    type: hmac
    algorithm: SHA-256
    key: "%s"
    signatureRef: "{{wrenchContext.request.headers.X-Signature}}"
    concatenateFields: ["{{wrenchContext.request.headers.X-Order}}"]
  endpoints:
    - {route: /checkout, method: post, actionId: create, idempId: orders, rateLimitId: twice}
actions:
  - id: create
    type: httpRequest
    trigger: {after: {contractMapId: public}}
    http: {request: {method: post, url: "%s"}}
contract:
  maps:
    - {id: public, rename: ["id:receipt"], remove: [private]}`, secret, dest.URL))
	for _, tc := range []struct {
		name, id string
		sign     bool
		status   int
		effects  int32
	}{
		{"anonymous", "A1", false, 401, 0},
		{"accepted", "A1", true, 201, 1},
		{"anonymous replay", "A1", false, 401, 1},
		{"cached", "A1", true, 201, 1},
		{"limited", "B2", true, 429, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/checkout", strings.NewReader("{}"))
			r.Header.Set("X-Order", tc.id)
			if tc.sign {
				mac := hmac.New(sha256.New, []byte(secret))
				mac.Write([]byte(tc.id))
				r.Header.Set("X-Signature", hex.EncodeToString(mac.Sum(nil)))
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status || calls.Load() != tc.effects {
				t.Fatalf("status %d effects %d body %q", w.Code, calls.Load(), w.Body)
			}
			if w.Code == 201 && w.Body.String() != `{"receipt":"A1"}` {
				t.Errorf("unexpected public response %s", w.Body)
			}
			if w.Code != 201 && strings.Contains(w.Body.String(), "receipt") {
				t.Error("returned cached receipt on rejection")
			}
			if w.Code == 429 && w.Header().Get("Retry-After") == "" {
				t.Error("missing Retry-After")
			}
		})
	}
}
