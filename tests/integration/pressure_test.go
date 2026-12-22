package integration_test

import (
	"bytes"
	"net/http"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestParallelPayload(t *testing.T) {
	const clients = 4
	ready := make(chan struct{}, clients)
	release := make(chan struct{})
	h := productionProxy(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ready <- struct{}{}
		select {
		case <-release:
			echoPayload(w, r)
		case <-time.After(20 * time.Second):
			w.WriteHeader(504)
		}
	}))
	var before, during, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	var wg sync.WaitGroup
	for i := range clients {
		wg.Add(1)
		go func() {
			defer wg.Done()
			data := bytes.Repeat([]byte{byte(i), 0, 255, 127}, 1<<20)
			proxyRoundTrip(t, h, data)
		}()
	}
	deadline := time.NewTimer(15 * time.Second)
	defer deadline.Stop()
	for range clients {
		select {
		case <-ready:
		case <-deadline.C:
			close(release)
			wg.Wait()
			t.Fatal("uploads did not overlap")
		}
	}
	runtime.ReadMemStats(&during)
	close(release)
	wg.Wait()
	runtime.GC()
	runtime.ReadMemStats(&after)
	t.Logf("heap before=%d during=%d after GC=%d cumulative allocated=%d", before.HeapAlloc, during.HeapAlloc, after.HeapAlloc, after.TotalAlloc-before.TotalAlloc)
	if after.HeapAlloc > before.HeapAlloc+64<<20 {
		t.Errorf("retained more than 64 MiB after collection")
	}
}
