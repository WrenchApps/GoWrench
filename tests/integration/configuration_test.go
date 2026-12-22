package integration_test

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	settings "wrench/app/manifest/application_settings"
	"wrench/app/startup"
)

func TestConfigurationSources(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "nested")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	a, b := filepath.Join(root, "api.yaml"), filepath.Join(sub, "actions.yaml")
	for file, content := range map[string]string{
		a: `service: {name: "{{GW_TEST_SERVICE}}", version: "1"}
api:
  endpoints: [{route: /ready, method: get, actionId: respond}]`,
		b: `actions:
  - id: respond
    type: httpRequestMock
    http: {mock: {body: "{{GW_TEST_SERVICE}}", statusCode: 200}}`,
	} {
		if err := os.WriteFile(file, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	env := t.TempDir()
	t.Setenv("GW_TEST_SERVICE", "original")
	t.Setenv("APP_ENV", "fixture")
	t.Setenv("PATH_FOLDER_ENV_FILES", env+string(os.PathSeparator))
	for name, value := range map[string]string{".ENV": "default", ".ENV.fixture": "override"} {
		if err := os.WriteFile(filepath.Join(env, name), []byte("GW_TEST_SERVICE="+value+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	startup.LoadEnvsFiles()
	for _, tc := range []struct{ name, files, folder string }{{"explicit", b + "," + a, ""}, {"recursive", "", root}, {"conflict", a, root}, {"missing", filepath.Join(root, "absent"), ""}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PATH_FILE_CONFIG", tc.files)
			t.Setenv("PATH_FOLDER_CONFIG", tc.folder)
			path, err := startup.GetFileConfigPath()
			if tc.name == "conflict" {
				if err == nil {
					t.Fatal("accepted conflicting sources")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			docs, err := startup.LoadYamlFile(path)
			if tc.name == "missing" {
				if !os.IsNotExist(err) {
					t.Fatalf("expected missing file, got %v", err)
				}
				return
			}
			if err != nil || len(docs) != 2 {
				t.Fatalf("files=%d err=%v", len(docs), err)
			}
			cfg, err := settings.ParseMapToApplicationSetting(startup.EnvInterpolation(docs))
			if err != nil {
				t.Fatal(err)
			}
			w := httptest.NewRecorder()
			router(t, install(t, cfg)).ServeHTTP(w, httptest.NewRequest("GET", "/ready", nil))
			if cfg.Service.Name != "override" || w.Code != 200 || w.Body.String() != "override" {
				t.Errorf("unexpected configuration: %s %d %q", cfg.Service.Name, w.Code, w.Body)
			}
		})
	}
}
