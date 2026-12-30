package integration_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOutboundSecurityExample(t *testing.T) {
	for _, tc := range []struct {
		name string
		deny bool
		want int
	}{
		{"local exception", false, 200}, {"missing private permission", true, 502},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := loadExample(t, "outbound-security")
			server := httptest.NewUnstartedServer(nil)
			defer server.Close()
			origin := "http://" + server.Listener.Addr().String()
			cfg.Actions[0].Http.Request.Url = origin + "/items"
			cfg.Outbound.AllowedOrigins = []string{origin}
			if tc.deny {
				cfg.Outbound.AllowedPrivateCIDRs = nil
			}
			handler := router(t, cfg)
			server.Config.Handler = handler
			server.Start()
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/catalog", nil))
			if w.Code != tc.want || (!tc.deny && w.Body.String() != `{"items":[]}`) {
				t.Errorf("unexpected result %d %s", w.Code, w.Body)
			}
		})
	}
}
