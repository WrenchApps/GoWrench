package integration_test

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
	"wrench/app/cross_validation"
	settings "wrench/app/manifest/application_settings"
	"wrench/app/startup/keys"
	"wrench/app/startup/tls_load"
)

func TestRootExamples(t *testing.T) {
	files, err := filepath.Glob("../../configApp*.yaml")
	if err != nil || len(files) < 17 {
		t.Fatalf("example inventory: %d, %v", len(files), err)
	}
	for _, file := range files {
		for _, page := range []string{"examples.md", "pt-br/examples.md"} {
			if !strings.Contains(readDoc(t, page), "/"+filepath.Base(file)+")") {
				t.Errorf("%s missing from %s", file, page)
			}
		}
		t.Run(filepath.Base(file), func(t *testing.T) {
			// Isolate the global TLS and key registries from other tests.
			if filepath.Base(file) == "configAppTls.yaml" && os.Getenv("GW_TLS_FIXTURE") != "1" {
				cmd := exec.Command(os.Args[0], "-test.run=^TestRootExamples$/^configAppTls.yaml$")
				cmd.Env = append(os.Environ(), "GW_TLS_FIXTURE=1")
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%v: %s", err, out)
				}
				return
			}
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			dec := yaml.NewDecoder(bytes.NewReader(data))
			dec.KnownFields(true)
			if err := dec.Decode(new(settings.ApplicationSettings)); err != nil {
				t.Error(err)
			}
			cfg, err := settings.ParseMapToApplicationSetting(map[string][]byte{file: data})
			if err != nil {
				t.Fatal(err)
			}
			install(t, cfg)
			if filepath.Base(file) == "configAppTls.yaml" {
				srv := httptest.NewTLSServer(nil)
				defer srv.Close()
				cert := srv.TLS.Certificates[0]
				der, err := x509.MarshalPKCS8PrivateKey(cert.PrivateKey)
				if err != nil {
					t.Fatal(err)
				}
				cfg.Keys[0].PrivateRsaKeyDERBase64 = base64.StdEncoding.EncodeToString(der)
				cfg.Tls[0].CertificateBase64 = base64.StdEncoding.EncodeToString(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]}))
				cfg.Tls[0].CaBase64 = cfg.Tls[0].CertificateBase64
				cfg.Tls[0].IntermediateBase64 = ""
				keys_load.LoadKeys()
				tls_load.LoadTls(context.Background())
				if len(tls_load.ErrorLoadTls) > 0 {
					t.Fatal(tls_load.ErrorLoadTls)
				}
			}
			result := cfg.Valid()
			// DynamoDB cross-validation depends on the live table registry.
			if filepath.Base(file) != "configAppDynamodb.yaml" {
				result.Append(cross_validation.Valid())
			}
			if result.HasError() {
				t.Error(result.GetErrors())
			}
		})
	}
}
