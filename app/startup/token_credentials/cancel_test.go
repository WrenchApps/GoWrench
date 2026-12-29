package token_credentials

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	settings "wrench/app/manifest/application_settings"
	credential "wrench/app/manifest/token_credential_settings"
)

func TestRefreshCancellation(t *testing.T) {
	started, stopped := make(chan struct{}), make(chan struct{})
	issuer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		close(started)
		select {
		case <-r.Context().Done():
			close(stopped)
		case <-time.After(3 * time.Second):
		}
	}))
	defer issuer.Close()
	previous := settings.ApplicationSettingsStatic
	defer func() { settings.ApplicationSettingsStatic = previous }()
	settings.ApplicationSettingsStatic = &settings.ApplicationSettings{TokenCredentials: []*credential.TokenCredentialSetting{
		{Id: "blocked", Type: credential.TokenCredentialClientCredential, IsOpaque: true, AuthEndpoint: issuer.URL, ClientCredential: &credential.ClientCredentialSetting{}},
	}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() { defer close(done); Run(ctx) }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("issuer never called")
	}
	cancel()
	for _, wait := range []chan struct{}{stopped, done} {
		select {
		case <-wait:
		case <-time.After(time.Second):
			t.Fatal("cancellation did not complete")
		}
	}
}
