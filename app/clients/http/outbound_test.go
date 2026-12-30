package client_http

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"wrench/app/manifest/security"
)

func TestOutboundPolicy(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/target", http.StatusFound)
			return
		}
		calls.Add(1)
	}))
	defer server.Close()
	permitted := &security.Outbound{AllowedOrigins: []string{server.URL}, AllowedPrivateCIDRs: []string{"127.0.0.1/32"}}
	for _, tc := range []struct {
		name         string
		policy       *security.Outbound
		path         string
		insecure, ok bool
	}{
		{"legacy redirect", nil, "/redirect", false, true},
		{"origin denied", &security.Outbound{AllowedOrigins: []string{"https://catalog.example.invalid"}}, "", false, false},
		{"loopback denied", &security.Outbound{AllowedOrigins: []string{server.URL}}, "", false, false},
		{"loopback exception", permitted, "", false, true},
		{"redirect denied", permitted, "/redirect", false, false},
		{"insecure denied", permitted, "", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls.Store(0)
			resp, err := HttpClientDo(t.Context(), &HttpClientRequestData{Url: server.URL + tc.path, Outbound: tc.policy, Insecure: tc.insecure})
			if tc.ok {
				if err != nil || resp.StatusCode != 200 || calls.Load() != 1 {
					t.Errorf("expected one success, calls=%d error=%v", calls.Load(), err)
				}
			} else if err == nil || calls.Load() != 0 {
				t.Errorf("expected denial before target, calls=%d error=%v", calls.Load(), err)
			}
		})
	}
}
