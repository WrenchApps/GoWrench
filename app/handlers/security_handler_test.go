package handlers

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"wrench/app/contexts"
	"wrench/app/manifest/security"
)

func TestGatewayReplay(t *testing.T) {
	p := &security.Replay{Window: 30, RedisID: "test", Key: strings.Repeat("a", 32)}
	req := httptest.NewRequest("POST", "/orders?q=1", nil)
	nonce := "abcdefghijklmnop"
	req.Header.Set("X-Timestamp", "100")
	req.Header.Set("X-Nonce", nonce)
	mac := hmac.New(sha256.New, []byte(p.Key))
	fmt.Fprintf(mac, "100\n%s\nPOST\n/orders?q=1\nbody", nonce)
	req.Header.Set("X-Signature", fmt.Sprintf("%x", mac.Sum(nil)))
	calls := 0
	store := func(_ context.Context, id, key string, ttl time.Duration) (bool, error) {
		calls++
		if ttl != 61*time.Second || id != "test" || strings.Contains(key, nonce) {
			t.Fatal("invalid replay claim")
		}
		return calls == 1, nil
	}
	for _, c := range []struct {
		body   string
		now    int64
		status int
	}{
		{"changed", 100, 401}, {"body", 131, 401}, {"body", 69, 401}, {"body", 70, 0}, {"body", 130, 409},
	} {
		if code := checkReplay(req, []byte(c.body), p, time.Unix(c.now, 0), store); code != c.status {
			t.Fatal(c, code)
		}
	}
	if calls != 2 {
		t.Fatal(calls)
	}
	if code := checkReplay(req, []byte("body"), p, time.Unix(100, 0), claimNonce); code != 503 {
		t.Fatal(code)
	}
}

func TestGatewayExternal(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serveTestDecision(t, w, r)
	}))
	defer srv.Close()
	w := &contexts.WrenchContext{Request: httptest.NewRequest("POST", "/orders", nil)}
	w.Request.Header.Set("Authorization", "Bearer opaque")
	b := new(contexts.BodyContext)
	b.SetBody([]byte("body"))
	client := srv.Client()
	client.CheckRedirect = decisionClient.CheckRedirect
	for _, c := range []struct {
		token, scope, opa, waf string
		status                 int
	}{
		{"/token", "read", "/allow", "/inspect", 0},
		{"/inactive", "read", "/allow", "/inspect", 401},
		{"/token", "rea", "/allow", "/inspect", 403},
		{"/token", "read", "/deny", "/inspect", 403},
		{"/token", "read", "/allow", "/deny", 403},
		{"/token", "read", "/redirect", "/inspect", 503},
		{"/token", "read", "/allow", "/missing", 503},
	} {
		p := &security.Rule{Policy: security.Policy{Introspection: &security.Introspection{URL: srv.URL + c.token, ClientID: "demo", Secret: "secret", Scopes: []string{c.scope}}, Authorization: srv.URL + c.opa, WAF: srv.URL + c.waf}}
		if code := checkServices(client, p, w, b); code != c.status {
			t.Fatal(c, code)
		}
	}
}

func serveTestDecision(t *testing.T, w http.ResponseWriter, r *http.Request) {
	t.Helper()
	if r.Method != "POST" {
		t.Error("wrong method")
	}
	switch r.URL.Path {
	case "/token":
		user, pass, ok := r.BasicAuth()
		if !ok || user != "demo" || pass != "secret" || r.FormValue("token") != "opaque" {
			t.Error("invalid introspection request")
		}
		fmt.Fprint(w, `{"active":true,"scope":"read write","sub":"demo"}`)
	case "/inactive":
		fmt.Fprint(w, `{"active":false}`)
	case "/allow", "/inspect":
		var payload struct{ Input map[string]any }
		if json.NewDecoder(r.Body).Decode(&payload) != nil || payload.Input["subject"] != "demo" || r.Header.Get("Authorization") != "" {
			t.Error("decision input")
		}
		if r.URL.Path == "/inspect" {
			if payload.Input["bodyBase64"] != "Ym9keQ==" {
				t.Error("inspection body")
			}
		} else if payload.Input["bodyBase64"] != nil {
			t.Error("unexpected body")
		}
		fmt.Fprint(w, `{"result":true}`)
	case "/deny":
		fmt.Fprint(w, `{"result":false}`)
	case "/redirect":
		http.Redirect(w, r, "/allow", http.StatusFound)
	default:
		fmt.Fprint(w, "{}")
	}
}
