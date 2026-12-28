package integration_test

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"wrench/app"
	"wrench/app/cross_validation"
	settings "wrench/app/manifest/application_settings"
)

const scopedManifest = `service: {name: scoped, version: "1"}
connections:
  redis: [{id: cache, addresses: ["redis:6379"], tls: false}]
idemps:
  - id: orders
    redisConnectionId: cache
    key: "{{wrenchContext.request.headers.X-Order}}"
    scope: "{{wrenchContext.request.token.claims.tenant}}"
    ttlInSeconds: 60
api:
  authorization: {type: jwks, jwksUrl: "%s", algorithm: RS256}
  endpoints: [{route: /orders, method: post, idempId: orders, actionId: create}]
actions:
  - id: create
    type: httpRequestMock
    runEvenIfFlowHasError: true
    http: {mock: {statusCode: 201, body: "created"}}
`

func TestIdempScopeValidation(t *testing.T) {
	raw := fmt.Sprintf(scopedManifest, "https://example.invalid")
	for _, source := range []string{"", "tenant", "{{bodyContext.tenant}}", "{{wrenchContext.request.headers.}}"} {
		cfg := install(t, parse(t, strings.Replace(raw, "{{wrenchContext.request.token.claims.tenant}}", source, 1)))
		if !cfg.Valid().HasError() || !cfg.ValidateIdempScopes().HasError() {
			t.Fatal(source)
		}
	}
	if _, err := settings.ParseToApplicationSetting([]byte("idemps: [{id: orders, scope: null}]")); err == nil {
		t.Fatal("null scope accepted")
	}
	for _, anon := range []bool{false, true} {
		cfg := install(t, parse(t, raw))
		if anon {
			cfg.Api.Endpoints[0].EnableAnonymous = true
		} else {
			cfg.Api.Authorization = nil
		}
		r := cross_validation.Valid()
		if !strings.Contains(strings.Join(r.GetErrors(), " "), "orders].scope requires JWKS") {
			t.Fatal(r.GetErrors())
		}
	}
}
func TestIdempScopeAuthorization(t *testing.T) {
	if err := initIssuer(); err != nil {
		t.Fatal(err)
	}
	old := app.IdempDuration
	t.Cleanup(func() { app.IdempDuration = old })
	app.IdempDuration, _ = app.Meter.Float64Histogram("test_idemp")
	h := router(t, install(t, parse(t, fmt.Sprintf(scopedManifest, issuer.URL))))
	for _, status := range []int{401, 400} {
		r := httptest.NewRequest("POST", "/orders", nil)
		r.Header.Set("X-Order", "42")
		r.Header.Set("X-Tenant", "ignored")
		if status == 400 {
			token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{"exp": time.Now().Add(time.Hour).Unix()})
			token.Header["kid"] = "fixture"
			signed, e := token.SignedString(signingKey)
			if e != nil {
				t.Fatal(e)
			}
			r.Header.Set("Authorization", "Bearer "+signed)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status || w.Header().Get("Content-Type") != "text/plain" {
			t.Fatalf("got %d %s", w.Code, w.Body)
		}
	}
}
