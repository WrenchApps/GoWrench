package application_settings

import "testing"

func TestOutboundMerge(t *testing.T) {
	const policy = `outbound: {allowedOrigins: ["https://catalog.example.invalid"]}`
	const action = `actions: [{id: fetch, type: httpRequest, http: {request: {insecure: true, method: get, url: "https://catalog.example.invalid"}}}]`
	for _, parts := range [][]string{{policy, action}, {action, policy}} {
		cfg := new(ApplicationSettings)
		for _, part := range parts {
			next, err := ParseToApplicationSetting([]byte(part))
			if err != nil {
				t.Fatal(err)
			}
			if err := cfg.Merge(next); err != nil {
				t.Fatal(err)
			}
		}
		if cfg.Outbound == nil || cfg.PrepareSecurity() == nil {
			t.Fatal("missing policy or insecure action accepted")
		}
		cfg.Actions[0].Http.Request.Insecure = false
		if err := cfg.PrepareSecurity(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ParseMapToApplicationSetting(map[string][]byte{"a": []byte(policy), "b": []byte(policy)}); err == nil {
		t.Fatal("accepted duplicate outbound policies")
	}
}
