package integration_test

import (
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	contexts "wrench/app/contexts"
	"wrench/app/handlers"
	settings "wrench/app/manifest/application_settings"
	"wrench/app/startup/connections"
)

const storageManifest = `service: {name: objects, version: "1"}
connections:
  storage: [{id: docs, provider: memory}]
api:
  endpoints:
    - {route: /put, method: post, actionId: upload}
    - {route: /get, method: get, actionId: download}
    - {route: /list, method: get, actionId: list}
    - {route: /stat, method: get, actionId: stat}
    - {route: /exists, method: get, actionId: exists}
    - {route: /delete, method: delete, actionId: remove}
    - {route: /copy, method: post, flowActionId: [save, copy]}
actions:
  - id: upload
    type: objectStorage
    objectStorage: {connectionId: docs, operation: put, key: "{{wrenchContext.request.headers.X-Key}}", maxBytes: 4}
  - id: download
    type: objectStorage
    objectStorage: {connectionId: docs, operation: get, key: "{{wrenchContext.request.headers.X-Key}}"}
  - id: save
    type: objectStorage
    body: {preserveCurrentBody: true}
    objectStorage: {connectionId: docs, operation: get, key: docs/a}
  - id: copy
    type: objectStorage
    body: {use: "{{bodyContext.actions.save}}"}
    objectStorage: {connectionId: docs, operation: put, key: docs/b}
  - {id: list, type: objectStorage, objectStorage: {connectionId: docs, operation: list, prefix: docs/, limit: 1}}
  - {id: stat, type: objectStorage, objectStorage: {connectionId: docs, operation: stat, key: docs/a}}
  - {id: exists, type: objectStorage, objectStorage: {connectionId: docs, operation: exists, key: docs/a}}
  - {id: remove, type: objectStorage, objectStorage: {connectionId: docs, operation: delete, key: docs/a}}
`

func TestObjectStorage(t *testing.T) {
	providers := []string{"memory", fmt.Sprintf("local, local: {root: %q}", t.TempDir())}
	if endpoint := os.Getenv("GW_TEST_MINIO"); endpoint != "" {
		providers = append(providers, fmt.Sprintf("s3, s3: {bucket: storage-contract, region: us-east-1, pathStyle: true, endpoint: %q}", endpoint))
	}
	for _, provider := range providers {
		t.Log("testing", strings.Split(provider, ",")[0])
		cfg, e := settings.ParseToApplicationSetting([]byte(strings.Replace(storageManifest, "memory", provider, 1)))
		if e != nil {
			t.Fatal(e)
		}
		if e = connections.LoadStorage(context.Background(), cfg); e != nil {
			t.Fatal(e)
		}
		h := router(t, install(t, cfg))
		call := func(method, path, key, data string, status int, want string) {
			t.Helper()
			req := httptest.NewRequest(method, path, strings.NewReader(data))
			req.Header.Set("X-Key", key)
			req.Header.Set("Content-Type", "image/png")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != status || w.Body.String() != want {
				t.Fatalf("%s %s got %d %q", provider, path, w.Code, w.Body.String())
			}
			if path == "/get" && key == "docs/a" && status == 200 && w.Header().Get("Content-Type") != "image/png" {
				t.Error(w.Header())
			}
		}
		call("POST", "/put", "../file", "abc", 400, "Bad Request")
		call("POST", "/put", "", "abc", 400, "Bad Request")
		call("POST", "/put", "docs/a", "a\x00b", 200, `{"key":"docs/a"}`)
		call("POST", "/put", "docs/a", "12345", 413, "Request Entity Too Large")
		call("GET", "/get", "docs/a", "", 200, "a\x00b")
		call("GET", "/stat", "", "", 200, `{"key":"docs/a","size":3,"contentType":"image/png"}`)
		call("POST", "/copy", "", "original", 200, `{"key":"docs/b"}`)
		call("GET", "/get", "docs/b", "", 200, "a\x00b")
		call("GET", "/list", "", "", 200, `{"keys":["docs/a"],"next":"docs/a"}`)
		call("DELETE", "/delete", "", "", 200, `{"key":"docs/a"}`)
		call("GET", "/exists", "", "", 200, `{"exists":false}`)
		call("GET", "/get", "docs/a", "", 404, "Not Found")
		action := cfg.Actions[0]
		action.RunEvenIfFlowHasError = true
		store := cfg.Connections.StorageByID("docs").Client
		handler := handlers.ObjectStorageHandler{Action: action, Store: store}
		for _, w := range []*contexts.WrenchContext{{HasCache: true}, {Unauthorized: true}, {HasError: true}} {
			w.Request = httptest.NewRequest("POST", "/put", nil)
			w.Request.Header.Set("X-Key", "blocked")
			status := 200
			if w.HasError {
				status = 429
			}
			handler.Do(context.Background(), w, &contexts.BodyContext{HttpStatusCode: status})
			if ok, e := store.Exists(context.Background(), "blocked"); ok || e != nil {
				t.Fatal(ok, e)
			}
		}
	}
}

func TestStorageActionValidation(t *testing.T) {
	for _, tc := range []struct{ conn, op string }{
		{"local, local: {root: .}", "operation: get, key: x, provider: s3"},
		{"s3, s3: {bucket: docs, region: auto}", "operation: put, key: x, provider: local"},
		{"memory", "operation: put, key: x, s3: {}"},
		{"memory", "operation: list, limit: -1"},
		{"memory", "operation: stat, key: x, prefix: docs"},
		{"memory", "operation: get"},
		{"memory", "operation: presign, key: x"},
		{"memory", "operation: delete, key: x, maxBytes: 2"},
		{"memory", "operation: get, key: x, provider: s3"},
	} {
		text := fmt.Sprintf("connections: {storage: [{id: docs, provider: %s}]}\nactions: [{id: read, type: objectStorage, objectStorage: {connectionId: docs, %s}}]", tc.conn, tc.op)
		cfg, e := settings.ParseToApplicationSetting([]byte(text))
		if e != nil {
			t.Fatal(e)
		}
		if e = connections.LoadStorage(context.Background(), cfg); e == nil || !strings.Contains(e.Error(), "read") {
			t.Errorf("%s got %v", text, e)
		}
	}
	for _, a := range []string{"", " , objectStorage: {connectionId: missing, operation: list}"} {
		cfg, e := settings.ParseToApplicationSetting([]byte("actions: [{id: read, type: objectStorage" + a + "}]"))
		if e != nil {
			t.Fatal(e)
		}
		if e = connections.LoadStorage(context.Background(), cfg); e == nil {
			t.Fatal(a)
		}
	}
}
