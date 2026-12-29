package token_credentials

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
	credential "wrench/app/manifest/token_credential_settings"
)

func TestCredentialErrorRecovery(t *testing.T) {
	old, errs := tokenCredentials, CredentialErrors
	tokenCredentials = nil
	defer func() { tokenCredentials, CredentialErrors = old, errs }()
	var offline atomic.Bool
	offline.Store(true)
	issuer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if offline.Load() {
			w.WriteHeader(503)
			return
		}
		fmt.Fprintf(w, `{"access_token":"fixture","expires_in":%d}`, time.Now().Add(time.Hour).Unix())
	}))
	defer issuer.Close()
	settings := []*credential.TokenCredentialSetting{
		{Id: "first", Type: credential.TokenCredentialClientCredential, IsOpaque: true, AuthEndpoint: issuer.URL, ClientCredential: &credential.ClientCredentialSetting{}},
		{Id: "disabled", Disabled: true},
	}
	refreshCredentials(settings)
	if len(CurrentErrors()) != 1 {
		t.Fatal("lost credential error")
	}
	offline.Store(false)
	refreshCredentials(settings)
	if len(CurrentErrors()) != 0 || GetTokenCredentialById("first") == nil {
		t.Fatal("credential did not recover")
	}
}
