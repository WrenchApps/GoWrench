package application_settings

import (
	"testing"

	"wrench/app/manifest/action_settings"
	"wrench/app/manifest/api_settings"
)

func TestProxyActionValidation(t *testing.T) {
	previous := ApplicationSettingsStatic
	t.Cleanup(func() { ApplicationSettingsStatic = previous })
	for _, tc := range []struct {
		id        string
		kind      action_settings.ActionType
		wantError string
	}{
		{"request", action_settings.ActionTypeHttpRequest, ""},
		{"mock", action_settings.ActionTypeHttpRequestMock, ""},
		{"file", action_settings.ActionTypeFileReader, "when endpoint is Proxy the action type should be httpRequest or httpRequestMock"},
		{"missing", "", "action missing not found"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			cfg := &ApplicationSettings{Api: &api_settings.ApiSettings{
				Endpoints: []api_settings.EndpointSettings{{Route: "/proxy", IsProxy: true, ActionID: tc.id}},
			}}
			if tc.kind != "" {
				cfg.Actions = []*action_settings.ActionSettings{{Id: tc.id, Type: tc.kind}}
			}
			ApplicationSettingsStatic = cfg
			got := apiEndpointsValidation().GetErrors()
			if tc.wantError == "" && len(got) == 0 {
				return
			}
			if len(got) != 1 || got[0] != tc.wantError {
				t.Fatalf("got %v, want %q", got, tc.wantError)
			}
		})
	}
}
