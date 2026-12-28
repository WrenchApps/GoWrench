// Package local stores objects in an application-owned private directory.
package local

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"wrench/storage"
)

type Store struct{ root string }

func New(root string) (*Store, error) {
	if strings.TrimSpace(root) == "" {
		return nil, storage.ErrInvalid
	}
	dir, err := filepath.Abs(root)
	if err != nil {
		return nil, storage.ErrInvalid
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return nil, translate(err)
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return nil, storage.ErrInvalid
	}
	return &Store{dir}, nil
}
func translate(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, os.ErrNotExist):
		return storage.ErrNotFound
	case errors.Is(err, os.ErrPermission):
		return storage.ErrDenied
	default:
		return errors.Join(storage.ErrUnavailable, err)
	}
}
func filename(key string) string { return fmt.Sprintf("%x.obj", sha256.Sum256([]byte(key))) }

func (s *Store) Put(ctx context.Context, key string, r io.Reader, o storage.PutOptions) error {
	r, err := o.Reader(ctx, key, r)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(s.root, ".upload-")
	if err != nil {
		return translate(err)
	}
	defer os.Remove(f.Name())
	info := storage.ObjectInfo{Key: key, ContentType: o.ContentType}
	if err = json.NewEncoder(f).Encode(info); err == nil {
		_, err = io.Copy(f, r)
	}
	closeErr := f.Close()
	if err != nil {
		if errors.Is(err, storage.ErrTooLarge) || ctx.Err() != nil {
			return err
		}
		return translate(err)
	}
	if closeErr != nil {
		return translate(closeErr)
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return translate(os.Rename(f.Name(), filepath.Join(s.root, filename(key))))
}

// Read metadata and data from the same inode even during replacement.
func (s *Store) open(ctx context.Context, name string) (io.ReadCloser, storage.ObjectInfo, error) {
	var info storage.ObjectInfo
	path := filepath.Join(s.root, name)
	st, err := os.Lstat(path)
	if err != nil {
		return nil, info, translate(err)
	}
	if !st.Mode().IsRegular() {
		return nil, info, storage.ErrDenied
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, info, translate(err)
	}
	real, err := f.Stat()
	if err != nil || !real.Mode().IsRegular() {
		f.Close()
		return nil, info, storage.ErrDenied
	}
	b := bufio.NewReaderSize(f, 8192)
	header, err := b.ReadSlice('\n')
	if err != nil || json.Unmarshal(header, &info) != nil || filename(info.Key) != name {
		f.Close()
		return nil, info, storage.ErrUnavailable
	}
	info.Size = real.Size() - int64(len(header))
	return storage.Stream(ctx, struct {
		io.Reader
		io.Closer
	}{b, f}), info, nil
}
func (s *Store) Get(ctx context.Context, key string) (io.ReadCloser, storage.ObjectInfo, error) {
	if err := storage.Check(ctx, key); err != nil {
		return nil, storage.ObjectInfo{}, err
	}
	return s.open(ctx, filename(key))
}
func (s *Store) Stat(ctx context.Context, key string) (storage.ObjectInfo, error) {
	r, info, err := s.Get(ctx, key)
	if err == nil {
		r.Close()
	}
	return info, err
}
func (s *Store) Exists(ctx context.Context, key string) (bool, error) {
	_, err := s.Stat(ctx, key)
	if errors.Is(err, storage.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}
func (s *Store) Delete(ctx context.Context, key string) error {
	if err := storage.Check(ctx, key); err != nil {
		return err
	}
	err := os.Remove(filepath.Join(s.root, filename(key)))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return translate(err)
}
func (s *Store) List(ctx context.Context, o storage.ListOptions) (storage.ListResult, error) {
	if err := o.Validate(ctx); err != nil {
		return storage.ListResult{}, err
	}
	entries, err := os.ReadDir(s.root)
	if err != nil {
		return storage.ListResult{}, translate(err)
	}
	keys := []string{}
	for _, e := range entries {
		if err = ctx.Err(); err != nil {
			return storage.ListResult{}, err
		}
		if len(e.Name()) != 68 || !strings.HasSuffix(e.Name(), ".obj") {
			continue
		}
		r, m, err := s.open(ctx, e.Name())
		if errors.Is(err, storage.ErrNotFound) {
			continue
		}
		if err != nil {
			return storage.ListResult{}, err
		}
		r.Close()
		if m.Key > o.After && strings.HasPrefix(m.Key, o.Prefix) {
			keys = append(keys, m.Key)
		}
	}
	sort.Strings(keys)
	return storage.Page(keys, o.Limit), nil
}
