package gateway

import (
	"math/rand/v2"
	"net/http"
	"sync"
	"time"
)

type cbState int

const (
	cbClosed cbState = iota
	cbOpen
	cbHalfOpen
)

type hostBreaker struct {
	state       cbState
	failures    int
	openedAt    time.Time
	halfOpenTry bool
}

type CircuitBreaker struct {
	mu               sync.Mutex
	breakers         map[string]*hostBreaker
	failureThreshold int
	cooldown         time.Duration
}

func NewCircuitBreaker(failureThreshold int, cooldown time.Duration) *CircuitBreaker {
	if failureThreshold <= 0 {
		failureThreshold = 5
	}
	if cooldown <= 0 {
		cooldown = 30 * time.Second
	}
	return &CircuitBreaker{
		breakers:         make(map[string]*hostBreaker),
		failureThreshold: failureThreshold,
		cooldown:         cooldown,
	}
}

// IsHostHealthy reports whether host is eligible for weighted load balancing without
// mutating half-open probe state.
func (cb *CircuitBreaker) IsHostHealthy(host string) bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	b, ok := cb.breakers[host]
	if !ok || b.state == cbClosed {
		return true
	}
	if b.state == cbOpen && time.Since(b.openedAt) >= cb.cooldown {
		return true
	}
	return false
}

func (cb *CircuitBreaker) Allow(host string) bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	b, ok := cb.breakers[host]
	if !ok {
		return true
	}

	switch b.state {
	case cbClosed:
		return true
	case cbOpen:
		if time.Since(b.openedAt) >= cb.cooldown {
			b.state = cbHalfOpen
			b.halfOpenTry = true
			return true
		}
		return false
	case cbHalfOpen:
		if !b.halfOpenTry {
			b.halfOpenTry = true
			return true
		}
		return false
	default:
		return true
	}
}

func (cb *CircuitBreaker) RecordSuccess(host string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	delete(cb.breakers, host)
}

// RecordFailure records an upstream error and returns true on the exact transition
// into the open state so callers can emit a single alert without flooding.
func (cb *CircuitBreaker) RecordFailure(host string) bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	b, ok := cb.breakers[host]
	if !ok {
		b = &hostBreaker{state: cbClosed}
		cb.breakers[host] = b
	}

	if b.state == cbHalfOpen {
		b.state = cbOpen
		b.openedAt = time.Now()
		b.halfOpenTry = false
		return true
	}

	if b.state == cbOpen {
		return false
	}

	b.failures++
	if b.failures >= cb.failureThreshold {
		b.state = cbOpen
		b.openedAt = time.Now()
		return true
	}
	return false
}

func IsIdempotentRequest(method string, headers http.Header) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodPut, http.MethodDelete:
		return true
	default:
		return headers.Get("Idempotency-Key") != ""
	}
}

func RetryBackoff(attempt int) time.Duration {
	base := 50 * time.Millisecond
	shift := min(attempt, 5)
	delay := base * time.Duration(1<<shift)
	jitter := time.Duration(rand.Int64N(int64(delay / 2)))
	return delay + jitter
}
