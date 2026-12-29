package token_credentials

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
	"time"

	"wrench/app/auth"
	settings "wrench/app/manifest/application_settings"
	credential "wrench/app/manifest/token_credential_settings"
)

func TestTokenWindow(t *testing.T) {
	now := time.Now()
	for _, delta := range []time.Duration{-time.Hour, time.Minute, time.Hour} {
		exp := now.Add(delta).Unix()
		payload := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"exp":%d}`, exp)))
		token := auth.TokenData{AccessToken: "fixture." + payload + ".fixture", ExpiresIn: float64(exp)}
		token.LoadJwtPayload()
		for _, opaque := range []bool{false, true} {
			if token.IsExpired(0, opaque) != (delta < 0) || token.IsExpired(5, opaque) != (delta < 5*time.Minute) {
				t.Errorf("expiry window changed: delta=%s opaque=%v", delta, opaque)
			}
		}
	}
}

// Isolate package-level credential fixtures.
// Isolate it in a child test process and observe a complete first pass.
func TestTokenRefresh(t *testing.T) {
	const marker = "GOWRENCH_TEST_REFRESH_CHILD"
	if os.Getenv(marker) != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestTokenRefresh$", "-test.count=1")
		cmd.Env = append(os.Environ(), marker+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("credential worker: %v %s", err, out)
		}
		return
	}
	seen := make(chan string, 8)
	issuer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen <- r.FormValue("client_id")
		fmt.Fprintf(w, `{"access_token":"renewed","expires_in":%d}`, time.Now().Add(time.Hour).Unix())
	}))
	defer issuer.Close()
	cfg := new(settings.ApplicationSettings)
	settings.ApplicationSettingsStatic = cfg
	tokenCredentials = map[string]*auth.TokenData{
		"valid":   {ExpiresIn: float64(time.Now().Add(time.Hour).Unix())},
		"near":    {ExpiresIn: float64(time.Now().Add(time.Minute).Unix())},
		"expired": {ExpiresIn: 1},
	}
	for _, id := range []string{"valid", "disabled", "near", "expired", "new"} {
		cfg.TokenCredentials = append(cfg.TokenCredentials, &credential.TokenCredentialSetting{Id: id, Type: credential.TokenCredentialClientCredential, IsOpaque: true, Disabled: id == "disabled", AuthEndpoint: issuer.URL, ClientCredential: &credential.ClientCredentialSetting{ClientId: id, ClientSecret: "fixture"}})
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); Run(ctx) }()
	defer func() {
		cancel()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Error("worker did not stop")
		}
	}()
	for _, want := range []string{"near", "expired", "new"} {
		select {
		case id := <-seen:
			if id != want {
				t.Fatalf("issuer received %s want %s", id, want)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("missing request for %s", want)
		}
	}
}
