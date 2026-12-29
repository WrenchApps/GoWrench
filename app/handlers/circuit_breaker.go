package handlers

import (
	"sync"
	"time"
	client "wrench/app/clients/http"
	"wrench/app/contexts"
	"wrench/app/manifest/action_settings/http_settings"
)

func classifyResponse(w *contexts.WrenchContext, response *client.HttpClientResponseData, failed bool) outcome {
	if w.Request != nil && w.Request.Context().Err() != nil {
		return canceled
	}
	if failed || response == nil || response.StatusCode >= 500 {
		return failure
	}
	return success
}

// Closed has a zero retryAt. After retryAt, only the half-open probes enter.
// Each state transition invalidates late completions from the previous round.
type circuitBreaker struct {
	cfg        http_settings.CircuitBreaker
	mu         sync.Mutex
	generation uint64
	failures   int
	retryAt    time.Time
	admitted   int
	succeeded  int
}
type circuitAttempt struct {
	circuit    *circuitBreaker
	generation uint64
}
type outcome uint8

const (
	success outcome = iota
	failure
	canceled
)

func (c *circuitBreaker) admit(now time.Time) (circuitAttempt, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.retryAt.IsZero() {
		if now.Before(c.retryAt) || c.admitted >= c.cfg.HalfOpenRequests {
			return circuitAttempt{}, false
		}
		c.admitted++
	}
	return circuitAttempt{c, c.generation}, true
}

func (a circuitAttempt) finish(now time.Time, result outcome) {
	c := a.circuit
	c.mu.Lock()
	defer c.mu.Unlock()
	if a.generation != c.generation {
		return
	}
	if c.retryAt.IsZero() {
		switch result {
		case canceled:
			return
		case success:
			c.failures = 0
			return
		case failure:
			c.failures++
			if c.failures < c.cfg.FailureThreshold {
				return
			}
		}
	} else {
		switch result {
		case canceled:
			c.admitted--
			return
		case success:
			c.succeeded++
			if c.succeeded < c.cfg.HalfOpenRequests {
				return
			}
		}
	}
	c.generation++
	c.failures, c.admitted, c.succeeded = 0, 0, 0
	if result == failure {
		c.retryAt = now.Add(c.cfg.OpenTimeout)
	} else {
		c.retryAt = time.Time{}
	}
}
