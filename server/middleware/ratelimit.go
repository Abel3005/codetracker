package middleware

import (
	"net/http"
	"sync"
	"time"
)

type bucket struct {
	tokens    float64
	lastFill  time.Time
}

// RateLimit returns middleware that limits requests per API key using a token bucket.
func RateLimit(rate float64, burst int) func(http.Handler) http.Handler {
	var mu sync.Mutex
	buckets := make(map[string]*bucket)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("X-API-Key")
			if key == "" {
				// No API key — let auth middleware handle it
				next.ServeHTTP(w, r)
				return
			}

			mu.Lock()
			b, exists := buckets[key]
			if !exists {
				b = &bucket{tokens: float64(burst), lastFill: time.Now()}
				buckets[key] = b
			}

			// Refill tokens
			now := time.Now()
			elapsed := now.Sub(b.lastFill).Seconds()
			b.tokens += elapsed * rate
			if b.tokens > float64(burst) {
				b.tokens = float64(burst)
			}
			b.lastFill = now

			if b.tokens < 1 {
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte(`{"error":"rate limit exceeded"}`))
				return
			}

			b.tokens--
			mu.Unlock()

			next.ServeHTTP(w, r)
		})
	}
}
