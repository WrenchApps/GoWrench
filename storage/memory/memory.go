package memory

import (
	"bytes"
	"context"
	"io"
	"sort"
	"strings"
	"sync"
	"wrench/storage"
)

type object struct {
	info storage.ObjectInfo
	data []byte
}
type Store struct {
	mu    sync.RWMutex
	items map[string]object
}

func New() *Store { return &Store{items: make(map[string]object)} }
func (s *Store) Put(ctx context.Context, key string, r io.Reader, o storage.PutOptions) error {
	r, err := o.Reader(ctx, key, r)
	if err != nil {
		return err
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	s.items[key] = object{storage.ObjectInfo{Key: key, ContentType: o.ContentType, Size: int64(len(data))}, data}
	return nil
}
func (s *Store) find(ctx context.Context, key string) (object, error) {
	if err := storage.Check(ctx, key); err != nil {
		return object{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[key]
	if !ok {
		return object{}, storage.ErrNotFound
	}
	return item, nil
}
func (s *Store) Get(ctx context.Context, key string) (io.ReadCloser, storage.ObjectInfo, error) {
	item, err := s.find(ctx, key)
	if err != nil {
		return nil, storage.ObjectInfo{}, err
	}
	return storage.Stream(ctx, io.NopCloser(bytes.NewReader(item.data))), item.info, nil
}
func (s *Store) Stat(ctx context.Context, key string) (storage.ObjectInfo, error) {
	item, err := s.find(ctx, key)
	return item.info, err
}
func (s *Store) Exists(ctx context.Context, key string) (bool, error) {
	_, err := s.find(ctx, key)
	if err == storage.ErrNotFound {
		return false, nil
	}
	return err == nil, err
}
func (s *Store) Delete(ctx context.Context, key string) error {
	if err := storage.Check(ctx, key); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.items, key)
	return nil
}
func (s *Store) List(ctx context.Context, o storage.ListOptions) (storage.ListResult, error) {
	if err := o.Validate(ctx); err != nil {
		return storage.ListResult{}, err
	}
	keys := []string{}
	s.mu.RLock()
	for k := range s.items {
		if k > o.After && strings.HasPrefix(k, o.Prefix) {
			keys = append(keys, k)
		}
	}
	s.mu.RUnlock()
	sort.Strings(keys)
	return storage.Page(keys, o.Limit), ctx.Err()
}
