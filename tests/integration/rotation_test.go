package integration_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"github.com/golang-jwt/jwt/v4"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
	api "wrench/app/manifest/api_settings"
)

func TestJWKSRotation(t *testing.T) {
	// The application keeps the first JWKS globally. Isolate it from TestJWT.
	if os.Getenv("GW_ROTATION_CHILD") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestJWKSRotation$", "-test.timeout=20s")
		cmd.Env = append(os.Environ(), "GW_ROTATION_CHILD=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
		return
	}
	var active, reads atomic.Int32
	var keys, tokens [2]string
	for i := range keys {
		key, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatal(err)
		}
		keys[i] = fmt.Sprintf(`{"keys":[{"kid":"k%d","alg":"RS256","kty":"RSA","use":"sig","n":"%s","e":"AQAB"}]}`, i, base64.RawURLEncoding.EncodeToString(key.N.Bytes()))
		token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{"roles": []string{"reader"}})
		token.Header["kid"] = fmt.Sprintf("k%d", i)
		tokens[i], err = token.SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reads.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, keys[active.Load()])
	}))
	defer server.Close()
	cfg := loadExample(t, "hello")
	cfg.Api.Authorization = &api.AuthorizationSettings{Type: api.JWKSAuthorizationType, JwksUrl: server.URL, Algorithm: "RS256"}
	cfg.Api.Endpoints[0].Roles = []string{"reader"}
	h := router(t, cfg)
	check := func(i, status int) {
		t.Helper()
		r := httptest.NewRequest("GET", "/hello", nil)
		r.Header.Set("Authorization", "Bearer "+tokens[i])
		checkAccess(t, h, r, status)
	}
	check(0, 200)
	active.Store(1)
	check(1, 401)
	check(0, 200)
	if reads.Load() != 1 {
		t.Errorf("JWKS reads %d", reads.Load())
	}
}
