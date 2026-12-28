package integration_test

import (
	"context"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	settings "wrench/app/manifest/application_settings"
	"wrench/app/startup"
	"wrench/app/startup/connections"
)

func TestStorageExample(t *testing.T) {
	data, e := os.ReadFile("../../docs/examples/storage.yaml")
	if e != nil {
		t.Fatal(e)
	}
	t.Setenv("STORAGE_ROOT", strings.ReplaceAll(t.TempDir(), "\\", "/"))
	cfg, e := settings.ParseMapToApplicationSetting(startup.EnvInterpolation(map[string][]byte{"storage": data}))
	if e != nil {
		t.Fatal(e)
	}
	if e = connections.LoadStorage(context.Background(), cfg); e != nil {
		t.Fatal(e)
	}
	h := router(t, install(t, cfg))
	for _, tc := range []struct{ method, path, after, want string }{
		{"POST", "/upload", "", `{"key":"documents/demo"}`},
		{"GET", "/download", "", "example"},
		{"GET", "/documents", "", `{"keys":["documents/demo"]}`},
		{"GET", "/documents", "documents/demo", `{"keys":[]}`},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader("example"))
		req.Header.Set("X-File-Id", "demo")
		if tc.after != "" {
			req.Header.Set("X-After", tc.after)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 200 || w.Body.String() != tc.want {
			t.Errorf("%s %d %s", tc.path, w.Code, w.Body.String())
		}
	}
}
