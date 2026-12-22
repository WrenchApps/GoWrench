package integration_test

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"github.com/golang-jwt/jwt/v4"
	api "wrench/app/manifest/api_settings"
)

// GoWrench caches the first JWKS for the lifetime of the process.
var issuer *httptest.Server
var signingKey *rsa.PrivateKey

func TestMain(m *testing.M) {
	code := m.Run()
	if issuer != nil {
		issuer.Close()
	}
	os.Exit(code)
}

var initIssuer = sync.OnceValue(func() error {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}
	signingKey = key
	issuer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"keys":[{"kid":"fixture","alg":"RS256","kty":"RSA","use":"sig","n":"%s","e":"AQAB"}]}`, base64.RawURLEncoding.EncodeToString(key.N.Bytes()))
	}))
	return nil
})

func TestJWT(t *testing.T) {
	if err := initIssuer(); err != nil {
		t.Fatal(err)
	}
	cfg := loadExample(t, "hello")
	cfg.Api.Authorization = &api.AuthorizationSettings{Type: api.JWKSAuthorizationType, JwksUrl: issuer.URL, Algorithm: "RS256"}
	cfg.Api.Endpoints[0].Roles = []string{"reader"}
	cfg.Actions[0].RunEvenIfFlowHasError = true
	h := router(t, cfg)
	for _, tc := range []struct {
		name, role string
		status     int
	}{{"missing", "", 401}, {"forbidden", "viewer", 403}, {"allowed", "reader", 200}} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/hello", nil)
			if tc.role != "" {
				token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{"roles": []string{tc.role}})
				token.Header["kid"] = "fixture"
				signed, err := token.SignedString(signingKey)
				if err != nil {
					t.Fatal(err)
				}
				r.Header.Set("Authorization", "Bearer "+signed)
			}
			checkAccess(t, h, r, tc.status)
		})
	}
}

func TestHMAC(t *testing.T) {
	cfg := loadExample(t, "hello")
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	cfg.Api.Authorization = &api.AuthorizationSettings{Type: api.HMACAuthorizationType, Algorithm: "SHA-256", Key: string(key),
		SignatureRef:      "{{wrenchContext.request.headers.X-Signature}}",
		ConcatenateFields: []string{"{{wrenchContext.request.headers.X-Order}}"}}
	cfg.Actions[0].RunEvenIfFlowHasError = true
	h := router(t, cfg)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("order-1"))
	signature := hex.EncodeToString(mac.Sum(nil))
	for _, tc := range []struct {
		name, signature string
		status          int
	}{{"missing", "", 401}, {"invalid", "invalid", 401}, {"valid", signature, 200}} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/hello", nil)
			r.Header.Set("X-Order", "order-1")
			if tc.signature != "" {
				r.Header.Set("X-Signature", tc.signature)
			}
			checkAccess(t, h, r, tc.status)
		})
	}
}

func checkAccess(t *testing.T, h http.Handler, r *http.Request, status int) {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	want := http.StatusText(status)
	if status == 200 {
		want = `{"message":"Hello, GoWrench!"}`
	}
	if w.Code != status || w.Body.String() != want {
		t.Errorf("got %d %q, want %d %q", w.Code, w.Body.String(), status, want)
	}
}
