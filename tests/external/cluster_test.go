//go:build external

package external_test

import (
	"context"
	"encoding/json"

	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func replica(t *testing.T, binary, port, backend string) string {
	t.Helper()
	dir := t.TempDir()
	manifest := fmt.Sprintf(`service: {name: cluster, version: "1"}
connections:
  redis: [{id: cache, addresses: ["redis:6379"], tls: false}]
idemps:
  - {id: orders, redisConnectionId: cache, key: "{{wrenchContext.request.headers.X-Order}}", ttlInSeconds: 60}
  - {id: protected, redisConnectionId: cache, key: "{{wrenchContext.request.headers.X-Order}}", ttlInSeconds: 60, unknownResultTtlInSeconds: 3}
api:
  endpoints:
    - {route: /orders, method: post, idempId: orders, actionId: create}
    - {route: /protected, method: post, idempId: protected, actionId: protected-create}
actions:
  - id: protected-create
    type: httpRequest
    http:
      request: {method: post, url: "%[1]s", headers: {Idempotency-Key: "{{wrenchContext.request.headers.X-Order}}"}}
      response: {mapResponseHeaders: ["X-Receipt:X-Result"]}
  - id: create
    type: httpRequest
    http:
      request: {method: post, url: "%[1]s"}
      response: {mapResponseHeaders: ["X-Receipt:X-Result"]}`, backend)
	if binary == "cold" {
		manifest = strings.Replace(manifest, "name: cluster", "name: cold", 1)
	}
	path := filepath.Join(dir, "fixture.yaml")
	if err := os.WriteFile(path, []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/fixtures/" + binary)
	cmd.Dir = dir
	cmd.Env = []string{"PORT=" + port, "PATH_FILE_CONFIG=" + path}
	if binary == "cold" {
		cmd.Env = append(cmd.Env, "GORACE=halt_on_error=1 log_path=/tmp/cold-race")
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	base := "http://127.0.0.1:" + port
	client := http.Client{Timeout: time.Second}
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
		res, err := client.Get(base + "/hc")
		if err == nil {
			res.Body.Close()
			if res.StatusCode == 200 {
				return base + "/orders"
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("%s on %s did not start", binary, port)
	return ""
}

type receipt struct {
	status       int
	body, header string
	err          error
}

func placeOrder(url, id string) receipt {
	client := http.Client{Timeout: 35 * time.Second}
	req, err := http.NewRequest("POST", url, strings.NewReader(fmt.Sprintf(`{"id":"%s"}`, id)))
	if err != nil {
		return receipt{err: err}
	}
	req.Header.Set("X-Order", id)
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return receipt{err: err}
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	return receipt{res.StatusCode, string(b), res.Header.Get("X-Result"), err}
}

func TestCluster(t *testing.T) {
	if os.Getenv("GW_CLUSTER") != "1" {
		t.Skip("requires cluster.ps1")
	}
	var mu sync.Mutex
	calls := map[string]int{}
	count := func(id string) int { mu.Lock(); defer mu.Unlock(); return calls[id] }
	type barrier struct{ entered, release chan struct{} }
	blocked := map[string]barrier{
		"slow":     {make(chan struct{}), make(chan struct{})},
		"replaced": {make(chan struct{}), make(chan struct{})},
		"foreign":  {make(chan struct{}), make(chan struct{})},
	}
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct{ ID string }
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		id := input.ID
		mu.Lock()
		calls[id]++
		n := calls[id]
		mu.Unlock()
		switch {
		case id == "complete" && n == 1:
			w.WriteHeader(503)
			return
		case (id == "lost" || id == "uncertain") && n == 1:
			if id == "uncertain" && r.Header.Get("Idempotency-Key") != id {
				t.Error("missing upstream idempotency key")
			}
			// Record the effect, then drop the connection without sending a response.
			panic(http.ErrAbortHandler)
		case blocked[id].entered != nil && n == 1:
			close(blocked[id].entered)
			select {
			case <-blocked[id].release:
			case <-time.After(32 * time.Second):
			}
		case id == "shared":
			time.Sleep(250 * time.Millisecond)
		}
		w.Header().Set("X-Receipt", id)
		w.WriteHeader(201)
		fmt.Fprintf(w, "%s-%d", id, n)
	}))
	t.Cleanup(backend.Close)
	a := replica(t, "current", "9101", backend.URL)
	b := replica(t, "current", "9102", backend.URL)
	check := func(t *testing.T, got receipt, id string, n int) {
		t.Helper()
		if got.status != 201 || got.body != fmt.Sprintf("%s-%d", id, n) || got.header != id || got.err != nil {
			t.Errorf("%s attempt %d got %+v err=%v", id, n, got, got.err)
		}
	}
	t.Run("ColdStart", func(t *testing.T) {
		cold := replica(t, "cold", "9104", backend.URL)
		start := make(chan struct{})
		var wg sync.WaitGroup
		results := make([]receipt, 8)
		for i := range results {
			wg.Add(1)
			go func() { defer wg.Done(); <-start; results[i] = placeOrder(cold, fmt.Sprintf("first%d", i)) }()
		}
		close(start)
		wg.Wait()
		// Only the isolated race build stops on the first report. Never accept an unrelated crash.
		reports, err := filepath.Glob("/tmp/cold-race.*")
		if err != nil {
			t.Fatal(err)
		}
		if len(reports) > 0 {
			report, err := os.ReadFile(reports[0])
			if err != nil {
				t.Fatal(err)
			}
			t.Fatalf("race during concurrent startup:\n%s", report)
		}
		for i, result := range results {
			id := fmt.Sprintf("first%d", i)
			check(t, result, id, 1)
			if count(id) != 1 {
				t.Errorf("%s calls %d", id, count(id))
			}
		}
	})
	t.Run("UnknownResult", func(t *testing.T) {
		first := strings.TrimSuffix(a, "/orders") + "/protected"
		second := strings.TrimSuffix(b, "/orders") + "/protected"
		if got := placeOrder(first, "uncertain"); got.status != 502 {
			t.Fatalf("first %+v", got)
		}
		if got := placeOrder(second, "uncertain"); got.status != 409 || got.body != "Upstream result unknown" || got.header != "" || count("uncertain") != 1 {
			t.Fatalf("retry %+v calls %d", got, count("uncertain"))
		}
		if got := placeOrder(second, "complete"); got.status != 503 {
			t.Fatalf("complete %+v", got)
		}
		check(t, placeOrder(first, "complete"), "complete", 2)
		time.Sleep(3200 * time.Millisecond)
		check(t, placeOrder(second, "uncertain"), "uncertain", 2)
		check(t, placeOrder(first, "uncertain"), "uncertain", 2)
		if count("uncertain") != 2 {
			t.Errorf("unexpected effects %d", count("uncertain"))
		}
	})
	t.Run("Replicas", func(t *testing.T) {
		results := make(chan receipt, 2)
		for _, url := range []string{a, b} {
			go func() { results <- placeOrder(url, "shared") }()
		}
		for range 2 {
			check(t, <-results, "shared", 1)
		}
		if count("shared") != 1 {
			t.Fatal("duplicate order")
		}
	})
	t.Run("UpgradeAndRollback", func(t *testing.T) {
		old := replica(t, "previous", "9103", backend.URL)
		for _, pair := range []struct{ id, from, to string }{{"upgrade", old, a}, {"rollback", b, old}} {
			check(t, placeOrder(pair.from, pair.id), pair.id, 1)
			check(t, placeOrder(pair.to, pair.id), pair.id, 1)
			if count(pair.id) != 1 {
				t.Errorf("%s cache miss", pair.id)
			}
		}
	})
	waitExpiry := func(t *testing.T) {
		t.Helper()
		client := redis.NewClient(&redis.Options{Addr: "redis:6379"})
		defer client.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 26*time.Second)
		defer cancel()
		keys, err := client.Keys(ctx, "cluster:/orders:*:lock").Result()
		if err != nil || len(keys) != 1 {
			t.Fatalf("expected one active lock, got %v err %v", keys, err)
		}
		ttl, err := client.PTTL(ctx, keys[0]).Result()
		if err != nil || ttl < 10*time.Second || ttl > 20*time.Second {
			t.Fatalf("unexpected lock TTL %s err %v", ttl, err)
		}
		for {
			n, err := client.Exists(ctx, keys[0]).Result()
			if err != nil {
				t.Fatal(err)
			}
			if n == 0 {
				return
			}
			select {
			case <-ctx.Done():
				t.Fatal("lock did not expire")
			case <-time.After(200 * time.Millisecond):
			}
		}
	}
	t.Run("LostResponse", func(t *testing.T) {
		first := placeOrder(a, "lost")
		if first.err != nil || first.status != 502 || first.body != "Bad Gateway" || count("lost") != 1 {
			t.Errorf("first %+v calls %d", first, count("lost"))
		}
		retry := placeOrder(b, "lost")
		if retry.status != 409 || count("lost") != 1 {
			t.Errorf("retry %+v calls %d", retry, count("lost"))
		}
		waitExpiry(t)
		check(t, placeOrder(a, "lost"), "lost", 2)
		if count("lost") != 2 {
			t.Errorf("effects after expiry %d", count("lost"))
		}
	})
	startBlocked := func(t *testing.T, id string) func() {
		t.Helper()
		unblock := sync.OnceFunc(func() { close(blocked[id].release) })
		t.Cleanup(unblock)
		done := make(chan receipt, 1)
		go func() { done <- placeOrder(a, id) }()
		select {
		case <-blocked[id].entered:
		case <-time.After(4 * time.Second):
			t.Fatal("first operation never started")
		}
		return func() {
			unblock()
			check(t, <-done, id, 1)
		}
	}
	client := redis.NewClient(&redis.Options{Addr: "redis:6379"})
	defer client.Close()
	ctx := context.Background()
	activeLock := func(t *testing.T) string {
		t.Helper()
		keys, err := client.Keys(ctx, "cluster:/orders:*:lock").Result()
		if err != nil || len(keys) != 1 {
			t.Fatalf("expected one active lock, got %v err %v", keys, err)
		}
		return keys[0]
	}
	t.Run("LockExpiry", func(t *testing.T) {
		finish := startBlocked(t, "slow")
		key := activeLock(t)
		token, err := client.Get(ctx, key).Result()
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(21 * time.Second)
		if owner, err := client.Get(ctx, key).Result(); err != nil || owner != token {
			t.Errorf("lock ownership lost during processing: %v", err)
		}
		if retry := placeOrder(b, "slow"); retry.status != 409 {
			t.Errorf("expected conflict, got %+v", retry)
		}
		finish()
		check(t, placeOrder(b, "slow"), "slow", 1)
		if count("slow") != 1 {
			t.Errorf("effects %d", count("slow"))
		}
		dataKey := strings.TrimSuffix(key, ":lock") + ":data"
		if ttl, err := client.TTL(ctx, dataKey).Result(); err != nil || ttl < 55*time.Second || ttl > 60*time.Second {
			t.Errorf("cache TTL %v err %v", ttl, err)
		}
	})
	t.Run("LostOwnership", func(t *testing.T) {
		finish := startBlocked(t, "replaced")
		if n, err := client.Del(ctx, activeLock(t)).Result(); err != nil || n != 1 {
			t.Fatalf("cannot simulate loss of lock: %d %v", n, err)
		}
		check(t, placeOrder(b, "replaced"), "replaced", 2)
		finish()
		check(t, placeOrder(b, "replaced"), "replaced", 2)
		if count("replaced") != 2 {
			t.Errorf("effects %d", count("replaced"))
		}
	})
	t.Run("ForeignLock", func(t *testing.T) {
		finish := startBlocked(t, "foreign")
		key := activeLock(t)
		// A successor has acquired the lock but has not yet produced a receipt.
		if err := client.Set(ctx, key, "other-owner", 20*time.Second).Err(); err != nil {
			t.Fatal(err)
		}
		finish()
		if owner, err := client.Get(ctx, key).Result(); err != nil || owner != "other-owner" {
			t.Errorf("successor lock changed: %v", err)
		}
		dataKey := strings.TrimSuffix(key, ":lock") + ":data"
		if n, err := client.Exists(ctx, dataKey).Result(); err != nil || n != 0 {
			t.Errorf("stale owner wrote a receipt: count=%d err=%v", n, err)
		}
	})
}
