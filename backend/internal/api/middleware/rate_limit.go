package middleware

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

type rateLimitEntry struct {
	mu        sync.Mutex
	timestamps []time.Time
}

type RateLimiter struct {
	mu      sync.Map
	limit   int
	window  time.Duration
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{limit: limit, window: window}
	go rl.cleanup()
	return rl
}

func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		rl.mu.Range(func(key, value any) bool {
			entry := value.(*rateLimitEntry)
			entry.mu.Lock()
			if len(entry.timestamps) == 0 {
				rl.mu.Delete(key)
			}
			entry.mu.Unlock()
			return true
		})
	}
}

func (rl *RateLimiter) Allow(sessionID string) (bool, int) {
	v, _ := rl.mu.LoadOrStore(sessionID, &rateLimitEntry{})
	entry := v.(*rateLimitEntry)

	entry.mu.Lock()
	defer entry.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-rl.window)

	filtered := entry.timestamps[:0]
	for _, t := range entry.timestamps {
		if t.After(cutoff) {
			filtered = append(filtered, t)
		}
	}
	entry.timestamps = filtered

	if len(entry.timestamps) >= rl.limit {
		oldest := entry.timestamps[0]
		retryAfter := int(oldest.Add(rl.window).Sub(now).Seconds()) + 1
		return false, retryAfter
	}

	entry.timestamps = append(entry.timestamps, now)
	return true, 0
}

func RateLimit(rl *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sessionID := SessionIDFromContext(r.Context())
			if sessionID == "" {
				next.ServeHTTP(w, r)
				return
			}

			allowed, retryAfter := rl.Allow(sessionID)
			if !allowed {
				w.Header().Set("Retry-After", fmt.Sprintf("%d", retryAfter))
				writeError(w, http.StatusTooManyRequests, "rate_limit_exceeded",
					"Too many requests. Limit is 10 reservation requests per minute.")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
