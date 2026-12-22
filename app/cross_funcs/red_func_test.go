package cross_funcs

import (
	"sync"
	"testing"

	"github.com/go-redsync/redsync/v4"
)

func TestConcurrentRedsyncInitialization(t *testing.T) {
	// Only exercise lazy construction here. TestCluster uses live Redis clients.
	previous := redsyncs
	redsyncs = make(map[string]*redsync.Redsync)
	t.Cleanup(func() { redsyncs = previous })

	ids := [...]string{"orders", "billing"}
	var results [32]*redsync.Redsync
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results[i] = GetRedsyncInstance(ids[i%len(ids)])
		}()
	}
	close(start)
	wg.Wait()
	if results[0] == results[1] {
		t.Fatal("distinct connection IDs shared an instance")
	}
	for i, got := range results {
		if got == nil || got != results[i%len(ids)] {
			t.Fatalf("inconsistent instance for %s", ids[i%len(ids)])
		}
	}
}
