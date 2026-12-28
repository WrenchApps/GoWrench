package connections

import (
	"context"
	"strings"
	"testing"
	settings "wrench/app/manifest/application_settings"
)

func TestStorageValidation(t *testing.T) {
	for _, bad := range []string{
		"provider: memory, local: {root: dir}", "provider: memory, s3: {}", "provider: local, s3: {bucket: docs}", "provider: s3, local: {root: dir}", "provider: s3, s3: {bucket: docs}", "provider: s3, s3: {region: auto}", "provider: s3, s3: {region: auto, bucket: docs, endpoint: file:///tmp}", "provider: local, local: {root: dir, bucket: test}", "provider: local", "provider: azure", "provider: memory, bucket: test", "provider: memory}, {id: docs, provider: memory",
	} {
		cfg, e := settings.ParseToApplicationSetting([]byte("connections: {storage: [{id: docs, " + bad + "}]}"))
		if e != nil {
			t.Fatal(e)
		}
		if e = LoadStorage(context.Background(), cfg); e == nil || !strings.Contains(e.Error(), "docs") {
			t.Errorf("%s: %v", bad, e)
		}
	}
	for _, ids := range [][]string{{"a", "b"}, {"b", "a"}} {
		cfg := new(settings.ApplicationSettings)
		for _, id := range ids {
			part, e := settings.ParseToApplicationSetting([]byte("connections: {storage: [{id: " + id + ", provider: memory}]}"))
			if e != nil {
				t.Fatal(e)
			}
			if e = cfg.Merge(part); e != nil {
				t.Fatal(e)
			}
		}
		if e := LoadStorage(context.Background(), cfg); e != nil {
			t.Fatal(e)
		}
		if cfg.Connections.StorageByID("a").Client == cfg.Connections.StorageByID("b").Client {
			t.Fatal("shared clients")
		}
	}
	if e := LoadStorage(context.Background(), new(settings.ApplicationSettings)); e != nil {
		t.Fatal(e)
	}
}
