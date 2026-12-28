package auth

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/MicahParks/keyfunc"
	"github.com/golang-jwt/jwt/v4"
)

// Only configured URLs are used as cache keys, never data from a token.
var issuers sync.Map

type jwksCache struct {
	url        string
	mu         sync.Mutex
	keys       *keyfunc.JWKS
	loaded     time.Time
	retryAfter time.Time
	nextMiss   time.Time
	loading    chan struct{}
}

func issuerCache(url string) *jwksCache {
	if entry, ok := issuers.Load(url); ok {
		return entry.(*jwksCache)
	}
	entry, _ := issuers.LoadOrStore(url, &jwksCache{url: url})
	return entry.(*jwksCache)
}

func refreshInterval(seconds int32) time.Duration {
	if seconds == 0 {
		return 5 * time.Minute
	}
	return time.Duration(seconds) * time.Second
}

// LoadCertificates warms the same cache used by authentication.
func LoadCertificates(ctx context.Context, url string) {
	_, _ = issuerCache(url).lookup(ctx, nil, refreshInterval(0))
}

func (c *jwksCache) lookup(ctx context.Context, token *jwt.Token, ttl time.Duration) (any, error) {
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		c.mu.Lock()
		now := time.Now()
		fresh := c.keys != nil && now.Before(c.loaded.Add(ttl))
		if fresh {
			if token == nil {
				c.mu.Unlock()
				return nil, nil
			}
			key, err := c.keys.Keyfunc(token)
			if !errors.Is(err, keyfunc.ErrKIDNotFound) || now.Before(c.nextMiss) {
				c.mu.Unlock()
				return key, err
			}
		}
		// Readers with known, unexpired keys need not wait for a miss refresh.
		if done := c.loading; done != nil {
			c.mu.Unlock()
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-done:
				continue
			}
		}
		if now.Before(c.retryAfter) {
			c.mu.Unlock()
			return nil, errors.New("JWKS temporarily unavailable")
		}
		c.loading = make(chan struct{})
		c.mu.Unlock()

		keys, err := fetchKeys(ctx, c.url)
		c.mu.Lock()
		close(c.loading)
		c.loading = nil
		defer c.mu.Unlock()
		now = time.Now()
		cooldown := min(10*time.Second, ttl)
		if err != nil {
			if ctx.Err() == nil {
				c.retryAfter = now.Add(cooldown)
			}
			return nil, err
		}
		c.keys = keys
		c.loaded = now
		if fresh {
			c.nextMiss = now.Add(cooldown)
		}
		if token == nil {
			return nil, nil
		}
		key, err := keys.Keyfunc(token)
		if errors.Is(err, keyfunc.ErrKIDNotFound) {
			c.nextMiss = now.Add(cooldown)
		}
		return key, err
	}
}

func fetchKeys(ctx context.Context, url string) (*keyfunc.JWKS, error) {
	// No background refresh worker. Release the request context after this fetch.
	// keyfunc stores its context on the returned set. Avoid retaining request values.
	fetchCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stop := context.AfterFunc(ctx, cancel)
	defer stop()
	return keyfunc.Get(url, keyfunc.Options{Ctx: fetchCtx})
}
