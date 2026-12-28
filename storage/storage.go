// Package storage provides portable, case-sensitive object storage.
package storage

import (
	"context"
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

var (
	ErrNotFound    = errors.New("object not found")
	ErrInvalid     = errors.New("invalid storage input")
	ErrTooLarge    = errors.New("object too large")
	ErrUnavailable = errors.New("storage unavailable")
	ErrDenied      = errors.New("storage access denied")
)

type PutOptions struct {
	ContentType string
	MaxBytes    int64
}
type ObjectInfo struct {
	Key         string `json:"key"`
	Size        int64  `json:"size"`
	ContentType string `json:"contentType"`
}
type ListOptions struct {
	Prefix, After string
	Limit         int
}
type ListResult struct {
	Keys []string `json:"keys"`
	Next string   `json:"next,omitempty"`
}

// Storage is safe for concurrent use. Close the reader returned by Get.
// Delete is idempotent. List is ordered by key, After is exclusive.
type Storage interface {
	Put(context.Context, string, io.Reader, PutOptions) error
	Get(context.Context, string) (io.ReadCloser, ObjectInfo, error)
	Delete(context.Context, string) error
	Exists(context.Context, string) (bool, error)
	Stat(context.Context, string) (ObjectInfo, error)
	List(context.Context, ListOptions) (ListResult, error)
}

func Check(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !valid(key) || strings.TrimSpace(key) == "" || strings.HasSuffix(key, "/") {
		return ErrInvalid
	}
	return nil
}
func valid(key string) bool {
	if len(key) > 1024 || !utf8.ValidString(key) || strings.HasPrefix(key, "/") || strings.ContainsAny(key, "\\:\x00\r\n") || strings.Contains(key, "//") {
		return false
	}
	for _, part := range strings.Split(key, "/") {
		if part == "." || part == ".." {
			return false
		}
	}
	return true
}

func (o *ListOptions) Validate(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if o.Limit == 0 {
		o.Limit = 100
	}
	if o.Limit < 1 || o.Limit > 1000 || !valid(o.Prefix) || (o.After != "" && (Check(ctx, o.After) != nil || !strings.HasPrefix(o.After, o.Prefix))) {
		return ErrInvalid
	}
	return nil
}

func (o *PutOptions) Reader(ctx context.Context, key string, r io.Reader) (io.Reader, error) {
	if err := Check(ctx, key); err != nil {
		return nil, err
	}
	if r == nil || o.MaxBytes < 0 || len(o.ContentType) > 255 || strings.ContainsAny(o.ContentType, "\r\n\x00") {
		return nil, ErrInvalid
	}
	if o.ContentType == "" {
		o.ContentType = "application/octet-stream"
	}
	return &input{ctx: ctx, r: r, left: o.MaxBytes, limited: o.MaxBytes > 0}, nil
}

type input struct {
	ctx     context.Context
	r       io.Reader
	left    int64
	limited bool
}

func (i *input) Read(p []byte) (int, error) {
	if err := i.ctx.Err(); err != nil {
		return 0, err
	}
	if i.limited && int64(len(p)) > i.left {
		p = p[:i.left+1]
	}
	n, err := i.r.Read(p)
	if i.limited {
		i.left -= int64(n)
		if i.left < 0 {
			return 0, ErrTooLarge
		}
	}
	if e := i.ctx.Err(); e != nil {
		return 0, e
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return n, errors.Join(ErrUnavailable, err)
	}
	return n, err
}

// Stream checks cancellation between reads and owns the underlying closer.
func Stream(ctx context.Context, r io.ReadCloser) io.ReadCloser {
	return struct {
		io.Reader
		io.Closer
	}{&input{ctx: ctx, r: r}, r}
}

// Page consumes sorted matching keys.
func Page(keys []string, limit int) ListResult {
	result := ListResult{Keys: keys}
	if len(keys) > limit {
		result.Keys = keys[:limit]
		result.Next = keys[limit-1]
	}
	return result
}
