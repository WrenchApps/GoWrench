package tls_load

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	api "wrench/app/manifest/api_settings"
	settings "wrench/app/manifest/application_settings"
	"wrench/app/manifest/key_settings"
	"wrench/app/manifest/tls_settings"
	keys "wrench/app/startup/keys"
)

func TestGatewayMTLS(t *testing.T) {
	previous, configs, loadErrors := settings.ApplicationSettingsStatic, tlsConfig, ErrorLoadTls
	t.Cleanup(func() { settings.ApplicationSettingsStatic, tlsConfig, ErrorLoadTls = previous, configs, loadErrors })
	s := &settings.ApplicationSettings{Api: &api.ApiSettings{}}
	if config, err := ServerConfig(s); config != nil || err != nil {
		t.Fatal("expected plain HTTP")
	}
	s.Api.MTLS = &api.MTLSSettings{TLSID: "gateway"}
	if !s.ValidateTLSVerification().HasError() {
		t.Fatal("unknown TLS ID")
	}

	// Use the standard library's temporary test identity for the server.
	fixture := httptest.NewTLSServer(http.NotFoundHandler())
	defer fixture.Close()
	identity := fixture.TLS.Certificates[0]
	encode := func(der []byte) string {
		return base64.StdEncoding.EncodeToString(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	}
	entry := &tls_settings.TlsSettings{Id: "gateway", Type: "pem", CertificateBase64: encode(identity.Certificate[0]), KeyId: "gateway-key"}
	s.Tls = []*tls_settings.TlsSettings{entry}
	s.Keys = []*key_settings.KeySettings{{Id: entry.KeyId, PrivateRsaKeyDERBase64: base64.StdEncoding.EncodeToString(x509.MarshalPKCS1PrivateKey(identity.PrivateKey.(*rsa.PrivateKey)))}}
	if !s.ValidateTLSVerification().HasError() {
		t.Fatal("missing client CA")
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Test CA"}, IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	clientKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(2), NotBefore: ca.NotBefore, NotAfter: ca.NotAfter, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
	der, err := x509.CreateCertificate(rand.Reader, template, ca, &clientKey.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	entry.CaBase64 = encode(caDER)
	settings.ApplicationSettingsStatic = s
	keys.LoadKeys()
	LoadTls(t.Context())
	config, err := ServerConfig(s)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	server.TLS = config
	server.StartTLS()
	defer server.Close()
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	for _, tc := range []struct {
		name        string
		certificate tls.Certificate
	}{
		{"missing", tls.Certificate{}}, {"untrusted", identity}, {"trusted", tls.Certificate{Certificate: [][]byte{der}, PrivateKey: clientKey}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clientTLS := &tls.Config{RootCAs: roots, GetClientCertificate: func(*tls.CertificateRequestInfo) (*tls.Certificate, error) { return &tc.certificate, nil }}
			client := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{TLSClientConfig: clientTLS}}
			defer client.CloseIdleConnections()
			response, err := client.Get(server.URL)
			if err == nil {
				defer response.Body.Close()
			}
			if tc.name == "trusted" {
				if err != nil || response.StatusCode != 204 {
					t.Fatalf("expected verified connection, got %v, %v", response, err)
				}
			} else if err == nil {
				t.Fatal("unverified client reached handler")
			}
		})
	}
}

func TestGatewayMTLSMerge(t *testing.T) {
	server := []byte("api: {mtls: {tlsId: listener}}")
	route := []byte("api: {endpoints: [{method: get, route: /hello, actionId: hello}]}")
	for _, files := range []map[string][]byte{{"a": server, "b": route}, {"a": route, "b": server}} {
		cfg, err := settings.ParseMapToApplicationSetting(files)
		if err != nil || cfg.Api.MTLS == nil || cfg.Api.MTLS.TLSID != "listener" || len(cfg.Api.Endpoints) != 1 {
			t.Fatalf("merge lost server settings or routes: %v", err)
		}
	}
	if _, err := settings.ParseMapToApplicationSetting(map[string][]byte{"a": server, "b": server}); err == nil {
		t.Fatal("accepted conflicting listener settings")
	}
}
