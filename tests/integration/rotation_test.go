package integration_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	api "wrench/app/manifest/api_settings"

	"github.com/golang-jwt/jwt/v4"
)

func TestJWKSRotation(t *testing.T) {
	var active, reads atomic.Int32
	var items, keys, tokens [2]string
	for i := range keys {
		key, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatal(err)
		}
		items[i] = fmt.Sprintf(`{"kid":"k%d","alg":"RS256","kty":"RSA","use":"sig","n":"%s","e":"AQAB"}`, i, base64.RawURLEncoding.EncodeToString(key.N.Bytes()))
		keys[i] = fmt.Sprintf(`{"keys":[%s]}`, items[i])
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
	burst := func(i int) {
		var wg sync.WaitGroup
		start := make(chan struct{})
		for j := 0; j < 12; j++ {
			wg.Add(1)
			go func() { defer wg.Done(); <-start; check(i, 200) }()
		}
		close(start)
		wg.Wait()
	}
	burst(0)
	active.Store(1)
	burst(1)
	check(0, 401)
	check(0, 401)
	if reads.Load() != 2 {
		t.Errorf("JWKS reads %d", reads.Load())
	}

	// A different issuer must not inherit the first issuer's keys.
	var state, requests atomic.Int32
	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		switch state.Load() {
		case 0:
			fmt.Fprintf(w, `{"keys":[%s,%s]}`, items[0], items[1])
		case 1:
			fmt.Fprint(w, keys[1])
		default:
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	defer second.Close()
	cfg = loadExample(t, "hello")
	cfg.Api.Authorization = &api.AuthorizationSettings{Type: api.JWKSAuthorizationType, JwksUrl: second.URL, Algorithm: "RS256", JwksRefreshIntervalInSeconds: 1}
	h = router(t, cfg)
	check(0, 200)
	check(1, 200)
	state.Store(1)
	time.Sleep(1100 * time.Millisecond)
	check(0, 401) // Even without a new kid, retired keys must expire.
	check(1, 200)
	state.Store(2)
	time.Sleep(1100 * time.Millisecond)
	check(1, 401)
	check(1, 401)
	if requests.Load() != 3 {
		t.Fatalf("second issuer reads %d", requests.Load())
	}
	state.Store(1)
	time.Sleep(1100 * time.Millisecond)
	check(1, 200)
	if requests.Load() != 4 {
		t.Fatal("issuer did not recover")
	}

	var failures atomic.Int32
	offline := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		failures.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer offline.Close()
	cfg = loadExample(t, "hello")
	cfg.Api.Authorization = &api.AuthorizationSettings{Type: api.JWKSAuthorizationType, JwksUrl: offline.URL, Algorithm: "RS256"}
	h = router(t, cfg)
	check(1, 401)
	check(1, 401)
	if failures.Load() != 1 {
		t.Fatal("initial failure must be throttled")
	}
}

func TestJWKSRefreshSettings(t *testing.T) {
	for _, tc := range []struct {
		kind    string
		seconds int
		valid   bool
	}{
		{"jwks", 0, true}, {"jwks", 60, true}, {"jwks", -1, false}, {"hmac", 60, false},
	} {
		cfg := parse(t, fmt.Sprintf(`api:
  authorization: {type: %s, algorithm: RS256, jwksUrl: "https://example.invalid/keys", jwksRefreshIntervalInSeconds: %d}`, tc.kind, tc.seconds))
		s := cfg.Api.Authorization
		result := s.Valid()
		if int(s.JwksRefreshIntervalInSeconds) != tc.seconds || result.IsSuccess() != tc.valid || !tc.valid && !strings.Contains(strings.Join(result.GetErrors(), " "), "jwksRefreshIntervalInSeconds") {
			t.Errorf("settings %+v: %v", tc, result.GetErrors())
		}
	}
}
