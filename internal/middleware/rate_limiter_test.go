package middleware

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRateLimiterAllowEnforcesCapacity(t *testing.T) {
	limiter := NewRateLimiter(5, 2)

	if !limiter.Allow("192.0.2.1") {
		t.Fatal("expected first request to be allowed")
	}

	if !limiter.Allow("192.0.2.1") {
		t.Fatal("expected second request to be allowed")
	}

	if limiter.Allow("192.0.2.1") {
		t.Fatal("expected third request to be rejected")
	}
}

func TestRateLimiterAllowUsesSeparateBuckets(t *testing.T) {
	limiter := NewRateLimiter(1, 1)

	if !limiter.Allow("192.0.2.1") {
		t.Fatal("expected first client request to be allowed")
	}

	if !limiter.Allow("192.0.2.2") {
		t.Fatal("expected second client request to use a separate bucket")
	}

	if limiter.Allow("192.0.2.1") {
		t.Fatal("expected repeated request from first client to be rejected")
	}
}

func TestRateLimiterAllowRefillsTokens(t *testing.T) {
	limiter := NewRateLimiter(1, 1)
	clientID := "192.0.2.1"

	if !limiter.Allow(clientID) {
		t.Fatal("expected first request to be allowed")
	}

	limiter.mu.Lock()
	limiter.buckets[clientID].lastRefill = time.Now().Add(-time.Second)
	limiter.mu.Unlock()

	if !limiter.Allow(clientID) {
		t.Fatal("expected token to be refilled after one second")
	}
}

func TestRateLimiterMiddlewareReturnsTooManyRequests(t *testing.T) {
	limiter := NewRateLimiter(1, 1)

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	handler := limiter.Middleware(next)

	firstRequest := httptest.NewRequest(http.MethodGet, "/couriers", nil)
	firstRequest.RemoteAddr = "192.0.2.1:1234"
	firstResponse := httptest.NewRecorder()

	handler.ServeHTTP(firstResponse, firstRequest)

	if firstResponse.Code != http.StatusNoContent {
		t.Fatalf("expected first response status %d, got %d", http.StatusNoContent, firstResponse.Code)
	}

	secondRequest := httptest.NewRequest(http.MethodGet, "/couriers", nil)
	secondRequest.RemoteAddr = "192.0.2.1:5678"
	secondResponse := httptest.NewRecorder()

	handler.ServeHTTP(secondResponse, secondRequest)

	if secondResponse.Code != http.StatusTooManyRequests {
		t.Fatalf("expected second response status %d, got %d", http.StatusTooManyRequests, secondResponse.Code)
	}
}

func TestRateLimiterAllowConcurrentRequests(t *testing.T) {
	const capacity = 5

	limiter := NewRateLimiter(1, capacity)

	var allowed atomic.Int64
	var wg sync.WaitGroup

	for range 20 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			if limiter.Allow("192.0.2.1") {
				allowed.Add(1)
			}
		}()
	}

	wg.Wait()

	if got := allowed.Load(); got != capacity {
		t.Fatalf("expected exactly %d allowed requests, got %d", capacity, got)
	}
}
