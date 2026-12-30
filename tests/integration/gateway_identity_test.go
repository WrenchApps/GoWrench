package integration_test

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
	api "wrench/app/manifest/api_settings"
)

func TestGatewayJWT(t *testing.T) {
	if err := initIssuer(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		status int
	}{
		{"valid", 200}, {"string aud", 200}, {"expired", 401}, {"within skew", 200}, {"future", 401}, {"missing exp", 401}, {"issuer", 401}, {"audience", 401}, {"algorithm", 401}, {"partial scope", 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := loadExample(t, "hello")
			cfg.Api.Endpoints[0].Scopes = []string{"read"}
			cfg.Actions[0].RunEvenIfFlowHasError = true
			now := time.Now().Unix()
			claims := jwt.MapClaims{"iss": "test", "aud": []string{"other", "hello"}, "exp": now + 3600, "scope": "write read"}
			auth := api.AuthorizationSettings{Type: api.JWKSAuthorizationType, JwksUrl: issuer.URL, Algorithm: "RS256", Issuer: "test", Audiences: []string{"orders", "hello"}, RequireExpiration: true, ClockSkewInSeconds: 30}
			switch tc.name {
			case "string aud":
				claims["aud"] = "orders"
			case "expired":
				claims["exp"] = now - 120
			case "within skew":
				claims["exp"] = now - 3
			case "future":
				claims["nbf"] = now + 90
			case "missing exp":
				delete(claims, "exp")
			case "issuer":
				claims["iss"] = "other"
			case "audience":
				claims["aud"] = "other"
			case "algorithm":
				auth.Algorithm = "RS512"
			case "partial scope":
				claims["scope"] = "read:all"
			}
			cfg.Api.Authorization = &auth
			h := router(t, cfg)
			token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
			token.Header["kid"] = "fixture"
			signed, err := token.SignedString(signingKey)
			if err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest("GET", "/hello", nil)
			r.Header.Set("Authorization", "Bearer "+signed)
			checkAccess(t, h, r, tc.status)
		})
	}
}

func TestGatewayJWTSettings(t *testing.T) {
	for _, tc := range []string{"clockSkewInSeconds: -1", "clockSkewInSeconds: 301", "audiences: []", "audiences: [' ']"} {
		cfg := parse(t, "api:\n  authorization: {type: jwks, jwksUrl: https://example.invalid, algorithm: RS256, "+tc+"}")
		if !cfg.Api.Authorization.Valid().HasError() {
			t.Errorf("accepted %s", tc)
		}
	}
}
