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

func TestStorageS3Example(t *testing.T) {
	endpoint := os.Getenv("GW_TEST_MINIO")
	if endpoint == "" {
		t.Skip("requires disposable MinIO")
	}
	cfg := loadExample(t, "storage-s3")
	cfg.Connections.StorageByID("documents").S3.Endpoint = endpoint
	if err := connections.LoadStorage(t.Context(), cfg); err != nil {
		t.Fatal(err)
	}
	h := router(t, cfg)
	for _, tc := range []struct{ method, path, want string }{
		{"POST", "/upload", `{"key":"documents/demo"}`}, {"GET", "/download", "example"},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader("example"))
		req.Header.Set("X-File-Id", "demo")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 200 || w.Body.String() != tc.want {
			t.Fatalf("%s: %d %q", tc.path, w.Code, w.Body)
		}
	}
}

func TestStorageUploadHTTPBoundary(t *testing.T) {
	cfg, err := settings.ParseToApplicationSetting([]byte(strings.Replace(storageManifest, "actionId: upload", "actionId: upload, http: {maxRequestBodySize: 3}", 1)))
	if err != nil {
		t.Fatal(err)
	}
	if err = connections.LoadStorage(t.Context(), cfg); err != nil {
		t.Fatal(err)
	}
	h := router(t, install(t, cfg))
	for _, tc := range []struct {
		input  string
		length int64
		status int
	}{
		{"abc", -1, 200}, {"abcd", 4, 413}, {"abcd", -1, 413},
	} {
		r := httptest.NewRequest("POST", "/put", strings.NewReader(tc.input))
		r.ContentLength = tc.length
		r.Header.Set("X-Key", "docs/a")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatalf("length %d: got %d, want %d", tc.length, w.Code, tc.status)
		}
	}
	r := httptest.NewRequest("GET", "/get", nil)
	r.Header.Set("X-Key", "docs/a")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || w.Body.String() != "abc" {
		t.Fatalf("rejected upload changed the object: %d %q", w.Code, w.Body)
	}
}
