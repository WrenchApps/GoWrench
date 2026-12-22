package integration_test

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestFileReader(t *testing.T) {
	for _, tc := range []struct{ name, media, data string }{
		{"json", "application/json", `{"ok":true}`}, {"text", "text/plain", "Olá\n"}, {"bytes", "application/octet-stream", "\x00\xff"}, {"missing", "text/plain", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "fixture")
			if tc.name != "missing" {
				if err := os.WriteFile(path, []byte(tc.data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			cfg := parse(t, fmt.Sprintf(`service: {name: files, version: "1"}
api:
  endpoints: [{route: /read, method: get, actionId: read}]
actions:
  - id: read
    type: fileReader
    file:
      path: %q
      response: {statusCode: 202, contentType: "%s", headers: {X-File: fixture}}`, path, tc.media))
			w := httptest.NewRecorder()
			router(t, install(t, cfg)).ServeHTTP(w, httptest.NewRequest("GET", "/read", nil))
			if w.Header().Get("Content-Type") != tc.media {
				t.Errorf("type %v", w.Header())
			}
			if tc.name == "missing" {
				if w.Code != 500 || w.Body.Len() == 0 || w.Header().Get("X-File") != "" {
					t.Errorf("missing file: %d %v", w.Code, w.Header())
				}
				return
			}
			if w.Code != 202 || w.Body.String() != tc.data || w.Header().Get("X-File") != "fixture" {
				t.Errorf("got %d %q %v", w.Code, w.Body, w.Header())
			}
		})
	}
}
