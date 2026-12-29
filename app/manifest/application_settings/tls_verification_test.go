package application_settings

import (
	"strings"
	"testing"
)

func TestTLSVerificationPolicy(t *testing.T) {
	for _, enabled := range []string{"", "requireTLSVerification: true"} {
		cfg, err := ParseMapToApplicationSetting(map[string][]byte{
			"service": []byte("service:\n  name: test\n  version: 1\n  " + enabled),
			"other": []byte(`actions:
  - id: send
    type: httpRequest
    http: {request: {insecure: true}}
tokenCredentials:
  - id: issuer
    insecure: true`),
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(cfg.InsecureTLSFields()) != 2 {
			t.Fatal("expected action and credential")
		}
		result := cfg.ValidateTLSVerification()
		if enabled == "" {
			if result.HasError() {
				t.Fatal(result.GetErrors())
			}
			continue
		}
		msg := strings.Join(result.GetErrors(), ",")
		if !strings.Contains(msg, "actions[send].http.request.insecure") || !strings.Contains(msg, "tokenCredentials[issuer].insecure") {
			t.Fatal(msg)
		}
		cfg.Actions[0].Http.Request.Insecure = false
		cfg.TokenCredentials[0].Insecure = false
		if cfg.ValidateTLSVerification().HasError() {
			t.Error("verified requests rejected")
		}
	}
}
