package handlers

import (
	"sync"
	"testing"
	"time"
	"wrench/app/manifest/action_settings/http_settings"
)

func testBreaker() *circuitBreaker {
	return &circuitBreaker{cfg: http_settings.CircuitBreaker{Enabled: true, FailureThreshold: 2, OpenTimeout: time.Second, HalfOpenRequests: 2}}
}
func TestCircuitTransitions(t *testing.T) {
	c := testBreaker()
	now := time.Unix(100, 0)
	take := func() circuitAttempt {
		t.Helper()
		a, ok := c.admit(now)
		if !ok {
			t.Fatal("unexpected rejection")
		}
		return a
	}
	reject := func() {
		t.Helper()
		if _, ok := c.admit(now); ok {
			t.Fatal("expected rejection")
		}
	}
	stale := take()
	for _, result := range []outcome{failure, success, failure, canceled, failure} {
		take().finish(now, result)
	}
	stale.finish(now, success)
	reject()
	now = now.Add(time.Second)
	a, b := take(), take()
	reject()
	a.finish(now, failure)
	b.finish(now, success)
	reject()
	now = now.Add(time.Second)
	take().finish(now, canceled)
	take().finish(now, success)
	last := take()
	reject()
	last.finish(now, success)
	take()
	take()
	take()
}
func TestCircuitConcurrentProbes(t *testing.T) {
	c := testBreaker()
	now := time.Now()
	for range 2 {
		a, _ := c.admit(now)
		a.finish(now, failure)
	}
	now = now.Add(time.Minute)
	probes := make(chan circuitAttempt, 64)
	var wg sync.WaitGroup
	for range 64 {
		wg.Go(func() {
			if a, ok := c.admit(now); ok {
				probes <- a
			}
		})
	}
	wg.Wait()
	close(probes)
	if len(probes) != 2 {
		t.Fatalf("admitted %d probes", len(probes))
	}
	for a := range probes {
		wg.Go(func() { a.finish(now, success) })
	}
	wg.Wait()
	if _, ok := c.admit(now); !ok {
		t.Fatal("still open")
	}
}
func BenchmarkCircuit(b *testing.B) {
	c := testBreaker()
	for b.Loop() {
		a, ok := c.admit(time.Now())
		if !ok {
			b.Fatal("unexpected rejection")
		}
		a.finish(time.Now(), success)
	}
}
