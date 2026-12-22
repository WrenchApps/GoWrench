package integration_test

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	client "wrench/app/clients/http"
	keys "wrench/app/startup/keys"
	"wrench/app/startup/tls_load"
)

func TestTLSAndSignature(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	cert := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
	raw, err := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	encoded := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: raw})
	cfg := install(t, parse(t, fmt.Sprintf(`service: {name: signing, version: "1"}
keys:
  - id: ephemeral
    privateRsaKeyDERBase64: "%s"
tls:
  - id: outbound
    type: pem
    keyId: ephemeral
    certificateBase64: "%s"
api:
  endpoints: [{route: /sign, method: post, actionId: sign}]
actions:
  - id: sign
    type: funcSignature
    func:
      sign: {keyId: ephemeral, algorithm: SHA-256}`, base64.StdEncoding.EncodeToString(der), base64.StdEncoding.EncodeToString(encoded))))
	keys.LoadKeys()
	tls_load.LoadTls(context.Background())
	if len(keys.ErrorLoadKeys)+len(tls_load.ErrorLoadTls) > 0 {
		t.Fatal(keys.ErrorLoadKeys, tls_load.ErrorLoadTls)
	}
	t.Run("concurrent client settings", func(t *testing.T) {
		base, err := tls_load.GetTlsConfigById("outbound")
		if err != nil {
			t.Fatal(err)
		}
		var results [16]*http.Client
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range results {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				c, err := client.GetHttpClient(&client.HttpClientRequestData{TlsId: "outbound", Insecure: i%2 == 1})
				if err != nil {
					t.Error(err)
					return
				}
				results[i] = c
			}()
		}
		close(start)
		wg.Wait()
		for i, c := range results {
			if c == nil || c != results[i%2] {
				t.Fatalf("inconsistent HTTP client at index %d", i)
			}
			cfg := c.Transport.(*http.Transport).TLSClientConfig
			if cfg == base || cfg.InsecureSkipVerify != (i%2 == 1) || len(cfg.Certificates) == 0 {
				t.Fatalf("TLS settings not isolated for client %d", i)
			}
		}
	})
	t.Run("client certificate", func(t *testing.T) {
		clientTLS, err := tls_load.GetTlsConfigById("outbound")
		if err != nil {
			t.Fatal(err)
		}
		pool := x509.NewCertPool()
		pool.AppendCertsFromPEM(encoded)
		server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
		server.TLS = &tls.Config{ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: pool}
		server.StartTLS()
		defer server.Close()
		transport := server.Client().Transport.(*http.Transport).Clone()
		roots := transport.TLSClientConfig.RootCAs
		transport.TLSClientConfig = clientTLS.Clone()
		transport.TLSClientConfig.RootCAs = roots
		defer transport.CloseIdleConnections()
		client := http.Client{Transport: transport, Timeout: 5 * time.Second}
		res, err := client.Get(server.URL)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != 204 {
			t.Fatalf("status %d", res.StatusCode)
		}
	})
	t.Run("signature", func(t *testing.T) {
		const body = "order-42"
		w := httptest.NewRecorder()
		router(t, cfg).ServeHTTP(w, httptest.NewRequest("POST", "/sign", strings.NewReader(body)))
		if w.Code != 200 {
			t.Fatalf("status %d", w.Code)
		}
		digest := sha256.Sum256([]byte(body))
		if err := rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, digest[:], w.Body.Bytes()); err != nil {
			t.Fatal(err)
		}
	})
}
