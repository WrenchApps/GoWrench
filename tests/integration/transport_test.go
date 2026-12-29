package integration_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
	settings "wrench/app/manifest/application_settings"
)

func productionProxy(t testing.TB, dest http.Handler) http.Handler {
	t.Helper()
	srv := httptest.NewServer(dest)
	t.Cleanup(srv.Close)
	return proxyTo(t, srv.URL)
}

func proxyTo(t testing.TB, url string) http.Handler {
	cfg, err := settings.ParseToApplicationSetting([]byte(fmt.Sprintf(`service: {name: transport, version: "1"}
api:
  endpoints: [{route: /proxy, isProxy: true, actionId: send}]
actions:
  - id: send
    type: httpRequest
    http:
      request: {url: "%s/base"}`, url)))
	if err != nil {
		t.Fatal(err)
	}
	return router(t, install(t, cfg))
}

func TestClientCancellation(t *testing.T) {
	for _, mode := range []string{"proxy", "direct"} {
		t.Run(mode, func(t *testing.T) { testClientCancellation(t, mode) })
	}
}

func testClientCancellation(t *testing.T, mode string) {
	started := make(chan struct{})
	observed := make(chan bool, 1)
	dest := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
			observed <- true
		case <-time.After(time.Second):
			observed <- false
		}
	})
	var h http.Handler
	if mode == "proxy" {
		h = productionProxy(t, dest)
	} else {
		srv := httptest.NewServer(dest)
		defer srv.Close()
		cfg := parse(t, fmt.Sprintf(`service: {name: direct, version: "1"}
api:
  endpoints: [{route: /proxy/work, method: get, actionId: send}]
actions:
  - id: send
    type: httpRequest
    http: {request: {method: get, url: "%s"}}`, srv.URL))
		h = router(t, install(t, cfg))
	}
	front := httptest.NewServer(h)
	defer front.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", front.URL+"/proxy/work", nil)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		res, err := front.Client().Do(req)
		if res != nil {
			res.Body.Close()
		}
		done <- err
	}()
	select {
	case <-started:
		cancel()
	case <-ctx.Done():
		t.Fatal("destination never started")
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected client cancellation, got %v", err)
	}
	if !<-observed {
		t.Error("upstream was still active one second after cancellation")
	}
}

func proxyRoundTrip(t testing.TB, h http.Handler, body []byte) {
	t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/proxy/data", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/octet-stream")
	h.ServeHTTP(w, req)
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), body) {
		t.Fatalf("status %d bytes %d want %d", w.Code, w.Body.Len(), len(body))
	}
}

func echoPayload(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/octet-stream")
	io.Copy(w, r.Body)
}

func TestLargePayload(t *testing.T) {
	proxyRoundTrip(t, productionProxy(t, http.HandlerFunc(echoPayload)), bytes.Repeat([]byte{0, 255, 1, 2}, 1<<20))
}

func BenchmarkLargePayload(b *testing.B) {
	body := bytes.Repeat([]byte{0, 255, 1, 2}, 1<<20)
	h := productionProxy(b, http.HandlerFunc(echoPayload))
	b.SetBytes(int64(len(body)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		proxyRoundTrip(b, h, body)
	}
}

func TestProxyResources(t *testing.T) {
	var live atomic.Int32
	srv := httptest.NewUnstartedServer(http.HandlerFunc(echoPayload))
	srv.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		switch state {
		case http.StateNew:
			live.Add(1)
		case http.StateClosed:
			live.Add(-1)
		}
	}
	srv.Start()
	defer srv.Close()
	h := proxyTo(t, srv.URL)
	type sample struct {
		workers, connections int
		heap                 uint64
	}
	batch := func(n int) sample {
		for i := 0; i < n; i++ {
			proxyRoundTrip(t, h, []byte("fixture"))
		}
		runtime.GC()
		var stats runtime.MemStats
		runtime.ReadMemStats(&stats)
		return sample{runtime.NumGoroutine(), int(live.Load()), stats.HeapAlloc}
	}
	base := batch(10)
	end := batch(150)
	t.Logf("warm %+v end %+v", base, end)
	if end.connections > base.connections+3 || end.workers > base.workers+10 || end.heap > base.heap+16<<20 {
		t.Error("unexpected retained resources")
	}
}

func BenchmarkStreamingPayload(b *testing.B) {
	body := bytes.Repeat([]byte{0, 255, 1, 2}, 1<<20)
	dest := httptest.NewServer(http.HandlerFunc(echoPayload))
	b.Cleanup(dest.Close)
	h := router(b, install(b, streamingConfig(b, dest.URL)))
	b.SetBytes(int64(len(body)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		proxyRoundTrip(b, h, body)
	}
}
