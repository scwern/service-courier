package middleware

import (
	"log"
	"net"
	"net/http"
	"service-courier/internal/metrics"
	"sync"
	"time"
)

type bucket struct {
	tokens     float64
	lastRefill time.Time
	lastSeen   time.Time
}

type RateLimiter struct {
	mu       sync.Mutex
	buckets  map[string]*bucket
	rate     float64
	capacity float64
}

func NewRateLimiter(rate, capacity int) *RateLimiter {
	return &RateLimiter{
		buckets:  make(map[string]*bucket),
		rate:     float64(rate),
		capacity: float64(capacity),
	}
}

func (l *RateLimiter) Allow(clientID string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()

	clientBucket, exists := l.buckets[clientID]
	if !exists {
		l.buckets[clientID] = &bucket{
			tokens:     l.capacity - 1,
			lastRefill: now,
			lastSeen:   now,
		}

		return true
	}

	elapsed := now.Sub(clientBucket.lastRefill).Seconds()
	refilledTokens := elapsed * l.rate

	clientBucket.tokens = min(
		l.capacity,
		clientBucket.tokens+refilledTokens,
	)
	clientBucket.lastRefill = now
	clientBucket.lastSeen = now

	if clientBucket.tokens < 1 {
		return false
	}

	clientBucket.tokens--
	return true
}

func (l *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientID := clientIP(r)

		if !l.Allow(clientID) {
			path := routePattern(r)

			metrics.RateLimitExceededTotal.WithLabelValues(
				r.Method,
				path,
			).Inc()

			log.Printf(
				"rate limit exceeded ip=%s method=%s path=%s",
				clientID,
				r.Method,
				path,
			)

			http.Error(
				w,
				http.StatusText(http.StatusTooManyRequests),
				http.StatusTooManyRequests,
			)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}
