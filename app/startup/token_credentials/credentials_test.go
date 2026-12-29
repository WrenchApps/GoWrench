package token_credentials

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"wrench/app/auth"
	credential "wrench/app/manifest/token_credential_settings"
)

func TestCredentialAcquisition(t *testing.T) {
	for _, tc := range []struct {
		name  string
		fetch func(context.Context, *credential.TokenCredentialSetting) (*auth.TokenData, error)
	}{{"client", authenticateClientCredentials}, {"basic", basicCredentials}, {"custom", customAuthentication}} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
					t.Error("expected form POST")
				}
				if r.URL.Path == "/deny" {
					w.WriteHeader(401)
					return
				}
				if tc.name != "custom" && r.FormValue("grant_type") != "client_credentials" {
					t.Error("wrong grant")
				}
				switch tc.name {
				case "basic":
					user, password, ok := r.BasicAuth()
					if !ok || user != "fixture" || password != "sample" {
						t.Error("wrong basic authentication")
					}
				case "client":
					if r.FormValue("client_id") != "fixture" || r.FormValue("client_secret") != "sample" || r.FormValue("audience") != "orders" {
						t.Error("wrong client form")
					}
				case "custom":
					if r.FormValue("tenant") != "test" {
						t.Error("missing tenant")
					}
					fmt.Fprint(w, `{"data":{"value":"fixture-token"}}`)
					return
				}
				fmt.Fprint(w, `{"access_token":"fixture-token","token_type":"Bearer","expires_in":120}`)
			}))
			defer server.Close()
			cfg := &credential.TokenCredentialSetting{Id: "test", AuthEndpoint: server.URL, ForceReload: "2m",
				Basic:            &credential.BasicSetting{Username: "fixture", Password: "sample"},
				ClientCredential: &credential.ClientCredentialSetting{ClientId: "fixture", ClientSecret: "sample", Audiance: "orders"},
				Custom: &credential.CustomAuthentication{Method: "post", RequestHeaders: map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, RequestBody: map[string]string{"tenant": "test"},
					Configs: credential.CustomAuthenticationConfigurations{AccessTokenPropertyName: "data.value", TokenType: "Bearer", HeaderName: "X-Token"}}}
			token, err := tc.fetch(context.Background(), cfg)
			if err != nil {
				t.Fatal(err)
			}
			if token.AccessToken != "fixture-token" || token.TokenType != "Bearer" {
				t.Fatal("unexpected token response")
			}
			if tc.name == "custom" && (token.HeaderName != "X-Token" || token.ForceReloadSeconds != 120) {
				t.Error("custom token metadata changed")
			}
			cfg.AuthEndpoint += "/deny"
			token, err = tc.fetch(context.Background(), cfg)
			if token != nil || err == nil || !strings.Contains(err.Error(), "401") {
				t.Errorf("expected rejection with 401, got %v", err)
			}
		})
	}
}
