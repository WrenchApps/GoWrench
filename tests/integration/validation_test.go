package integration_test

import (
	"strings"
	"testing"
	"wrench/app/cross_validation"
	settings "wrench/app/manifest/application_settings"
)

func TestManifestRejections(t *testing.T) {
	for _, tc := range []struct {
		name, fragment string
		change         func(*settings.ApplicationSettings)
	}{
		{"duplicate", "duplicated", func(c *settings.ApplicationSettings) { c.Actions = append(c.Actions, c.Actions[0]) }},
		{"unknown action", "not found", func(c *settings.ApplicationSettings) { c.Api.Endpoints[0].ActionID = "absent" }},
		{"unknown flow step", "not found", func(c *settings.ApplicationSettings) {
			c.Api.Endpoints[0].ActionID = ""
			c.Api.Endpoints[0].FlowActionID = []string{"greeting", "absent"}
		}},
		{"method", "method", func(c *settings.ApplicationSettings) { c.Api.Endpoints[0].Method = "invalid" }},
		{"service", "service.name", func(c *settings.ApplicationSettings) { c.Service.Name = "" }},
		{"rate limit", "rateLimitId", func(c *settings.ApplicationSettings) { c.Api.Endpoints[0].RateLimitId = "absent" }},
		{"idempotency", "idempId", func(c *settings.ApplicationSettings) { c.Api.Endpoints[0].IdempId = "absent" }},
		{"missing mock", "mock", func(c *settings.ApplicationSettings) { c.Actions[0].Http.Mock = nil }},
		{"type", "type", func(c *settings.ApplicationSettings) { c.Actions[0].Type = "invalid" }},
		{"status", "statusCode", func(c *settings.ApplicationSettings) { c.Actions[0].Http.Mock.StatusCode = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := loadExample(t, "hello")
			tc.change(c)
			result := c.Valid()
			result.Append(cross_validation.Valid())
			if !strings.Contains(strings.Join(result.GetErrors(), " "), tc.fragment) {
				t.Fatalf("want %q in %v", tc.fragment, result.GetErrors())
			}
		})
	}
	if _, err := settings.ParseToApplicationSetting([]byte("actions: [")); err == nil {
		t.Fatal("invalid YAML accepted")
	}
}
