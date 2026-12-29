package local

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"wrench/storage"
	"wrench/storage/contract"
)

func TestStorage(t *testing.T) {
	root := t.TempDir()
	s, e := New(root)
	if e != nil {
		t.Fatal(e)
	}
	contract.Run(t, s)
	s, e = New(root)
	if e != nil {
		t.Fatal(e)
	}
	if ok, e := s.Exists(context.Background(), "other"); !ok || e != nil {
		t.Fatal(ok, e)
	}
	if e = os.Symlink(t.TempDir(), filepath.Join(root, filename("link"))); e == nil {
		if _, e = s.Stat(context.Background(), "link"); !errors.Is(e, storage.ErrDenied) {
			t.Fatal(e)
		}
	}
}
