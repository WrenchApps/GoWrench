package tls_settings

import "testing"

func TestCertificateType(t *testing.T) {
	for _, tc := range []struct {
		kind  CertificateFileType
		valid bool
	}{{"pem", true}, {"crt", true}, {"der", false}, {"", false}} {
		t.Run(string(tc.kind), func(t *testing.T) {
			cfg := TlsSettings{Id: "fixture", Type: tc.kind, CertificateBase64: "dGVzdA==", KeyId: "key"}
			result := cfg.Valid()
			if result.IsSuccess() != tc.valid {
				t.Fatalf("type %q: want valid=%t, errors=%v", tc.kind, tc.valid, result.GetErrors())
			}
		})
	}
}
