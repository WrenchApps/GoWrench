// Package contract checks providers against the same observable behavior.
// Run requires a disposable store.
package contract

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"wrench/storage"
)

func Run(t *testing.T, s storage.Storage) {
	t.Helper()
	ctx := context.Background()
	key := "docs/a"
	put := func(k, v string, limit int64) error {
		return s.Put(ctx, k, struct{ io.Reader }{strings.NewReader(v)}, storage.PutOptions{ContentType: "image/png", MaxBytes: limit})
	}
	if ok, e := s.Exists(ctx, key); e != nil || ok {
		t.Fatal(ok, e)
	}
	if _, _, e := s.Get(ctx, key); !errors.Is(e, storage.ErrNotFound) {
		t.Fatal(e)
	}
	for _, bad := range []string{"", "../escape", "x/../a", "/root", "C:\\tmp", "a//b"} {
		if e := put(bad, "", 0); !errors.Is(e, storage.ErrInvalid) {
			t.Fatal(bad, e)
		}
	}
	for _, k := range []string{"docs/b", "other", key} {
		if e := put(k, "", 0); e != nil {
			t.Fatal(e)
		}
	}
	if e := put(key, "a\x00b", 3); e != nil {
		t.Fatal(e)
	}
	if e := put(key, "long", 3); !errors.Is(e, storage.ErrTooLarge) {
		t.Fatal(e)
	}
	info, e := s.Stat(ctx, key)
	if e != nil || info.Size != 3 || info.ContentType != "image/png" || info.Key != key {
		t.Fatal(info, e)
	}
	if ok, e := s.Exists(ctx, key); !ok || e != nil {
		t.Fatal(ok, e)
	}
	r, m, e := s.Get(ctx, key)
	if e != nil {
		t.Fatal(e)
	}
	b, e := io.ReadAll(r)
	r.Close()
	if string(b) != "a\x00b" || m != info || e != nil {
		t.Fatal(b, m, e)
	}
	page, e := s.List(ctx, storage.ListOptions{Prefix: "docs/", Limit: 1})
	if e != nil || page.Next != key || len(page.Keys) != 1 || page.Keys[0] != key {
		t.Fatal(page, e)
	}
	page, e = s.List(ctx, storage.ListOptions{Prefix: "docs/", After: page.Next, Limit: 1})
	if e != nil || page.Next != "" || len(page.Keys) != 1 || page.Keys[0] != "docs/b" {
		t.Fatal(page, e)
	}
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if e := s.Put(cancelCtx, key, strings.NewReader("bad"), storage.PutOptions{}); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if e := put(key, "concurrent", 0); e != nil {
				t.Error(e)
			}
			if _, e := s.Stat(ctx, key); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	for i := 0; i < 2; i++ {
		if e := s.Delete(ctx, key); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := s.Stat(ctx, key); !errors.Is(e, storage.ErrNotFound) {
		t.Fatal(e)
	}
}
