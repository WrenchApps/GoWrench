package integration_test

import (
	"fmt"
	"github.com/golang-jwt/jwt/v4"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestAuthorizationMatrix(t *testing.T) {
	if err := initIssuer(); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(201) }))
	defer dest.Close()
	cfg := parse(t, fmt.Sprintf(`service: {name: access, version: "1"}
api:
  authorization: {type: jwks, jwksUrl: "%s", algorithm: RS256}
  endpoints:
    - {route: /protected, method: get, actionId: call, roles: [reader, operator], scopes: [read, export], claims: ["tenant:sample"]}
    - {route: /public, method: get, actionId: call, enableAnonymous: true}
actions:
  - id: call
    type: httpRequest
    runEvenIfFlowHasError: true
    http: {request: {method: get, url: "%s"}}`, issuer.URL, dest.URL))
	h := router(t, install(t, cfg))
	for _, tc := range []struct {
		name string
		code int
	}{{"expired", 401}, {"missing role", 403}, {"missing scope", 403}, {"wrong tenant", 403}, {"allowed", 201}, {"anonymous", 201}} {
		t.Run(tc.name, func(t *testing.T) {
			claims := jwt.MapClaims{"exp": time.Now().Add(time.Hour).Unix(), "roles": []string{"reader", "operator"}, "scope": "read export", "tenant": "sample"}
			switch tc.name {
			case "expired":
				claims["exp"] = time.Now().Add(-time.Hour).Unix()
			case "missing role":
				claims["roles"] = []string{"reader"}
			case "missing scope":
				claims["scope"] = "read"
			case "wrong tenant":
				claims["tenant"] = "other"
			}
			r := httptest.NewRequest("GET", "/protected", nil)
			if tc.name == "anonymous" {
				r = httptest.NewRequest("GET", "/public", nil)
			} else {
				token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
				token.Header["kid"] = "fixture"
				signed, err := token.SignedString(signingKey)
				if err != nil {
					t.Fatal(err)
				}
				r.Header.Set("Authorization", "Bearer "+signed)
			}
			before := calls.Load()
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			want := int32(0)
			if tc.code == 201 {
				want = 1
			}
			if w.Code != tc.code || calls.Load()-before != want {
				t.Fatalf("got %d and %d calls, want %d and %d", w.Code, calls.Load()-before, tc.code, want)
			}
		})
	}
}
