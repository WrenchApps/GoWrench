package main

import (
	"testing"
	"time"
	"wrench/app/manifest/application_settings"
)

func TestHTTPServerConfig(t *testing.T) {
	cfg, err := application_settings.ParseMapToApplicationSetting(map[string][]byte{
		"service": []byte(`service: {name: test, version: "1", http: {readHeaderTimeout: 500ms, readTimeout: 1s, writeTimeout: 2s, idleTimeout: 1m, maxRequestBodySize: 1MiB, maxResponseBodySize: 2MB}}`),
		"api":     []byte(`api: {endpoints: [{route: /x, http: {maxRequestBodySize: 3KB}}]}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	global := cfg.Service.HTTPFor(nil)
	local := cfg.Service.HTTPFor(cfg.Api.Endpoints[0].HTTP)
	if global.MaxRequestBodySize != 1<<20 || local.MaxRequestBodySize != 3000 || local.MaxResponseBodySize != 2000000 {
		t.Fatalf("global %+v local %+v", global, local)
	}
	s := newHTTPServer(":0", nil, global)
	if s.ReadHeaderTimeout != 500*time.Millisecond || s.ReadTimeout != time.Second || s.WriteTimeout != 2*time.Second || s.IdleTimeout != time.Minute {
		t.Error("server timeouts not applied")
	}
}
