package handlers

import "testing"

func TestHTTPPrivacy(t *testing.T) {
	origin, authority := telemetryDestination("https://user:fixture@example.org:8443/private?token=fixture#fixture")
	if origin != "https://example.org:8443" || authority != "example.org:8443" {
		t.Error("unexpected destination")
	}
	if a, b := telemetryDestination("://fixture"); a != "" || b != "" {
		t.Error("invalid URL retained")
	}
	for _, tag := range []string{"Cookie", "X-Api-Key", "access_token", "{{wrenchContext.request.headers.Authorization}}", "{{wrenchContext.request.query.foo}}", "{{wrenchContext.request.uri}}", "{{user.password}}", "client_secret", "Set-Cookie"} {
		if !sensitiveTraceTag(tag) {
			t.Errorf("accepted %s", tag)
		}
	}
	if sensitiveTraceTag("{{id}}") {
		t.Error("ordinary tag dropped")
	}
}
