package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/portfolio/portfolio-api/internal/http/render"
)

// Default contact rate-limit parameters: at most 5 submissions per source IP
// per rolling 60-second window (Req 12.6).
const (
	defaultRateLimit  = 5
	defaultRateWindow = 60 * time.Second
)

// rateLimiter is an in-memory, per-IP sliding-window rate limiter. It tracks the
// timestamps of recent requests for each source IP and rejects a request once
// the configured limit is reached within the window (Req 12.6, 12.7).
//
// It is safe for concurrent use; access to the hits map is guarded by a mutex.
type rateLimiter struct {
	mu     sync.Mutex
	hits   map[string][]time.Time
	limit  int
	window time.Duration
	now    func() time.Time
}

// newRateLimiter constructs a rateLimiter with the given limit and window,
// falling back to the package defaults for non-positive values.
func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	if limit <= 0 {
		limit = defaultRateLimit
	}
	if window <= 0 {
		window = defaultRateWindow
	}
	return &rateLimiter{
		hits:   make(map[string][]time.Time),
		limit:  limit,
		window: window,
		now:    time.Now,
	}
}

// allow records a request from ip and reports whether it is within the limit.
// Timestamps older than the rolling window are pruned before the decision so
// the window slides continuously.
func (l *rateLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	cutoff := now.Add(-l.window)

	recent := l.hits[ip][:0]
	for _, t := range l.hits[ip] {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}

	if len(recent) >= l.limit {
		l.hits[ip] = recent
		return false
	}

	l.hits[ip] = append(recent, now)
	return true
}

// RateLimit returns chi-compatible middleware that limits each source IP to at
// most limit submissions per rolling window. The (limit+1)th request within the
// window receives a 429 RATE_LIMITED JSON envelope. Non-positive values fall
// back to the defaults (5 per 60s). It is intended to be scoped to the contact
// route rather than applied globally (Req 12.6, 12.7).
func RateLimit(limit int, window time.Duration) func(http.Handler) http.Handler {
	limiter := newRateLimiter(limit, window)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !limiter.allow(clientIP(r)) {
				render.Error(w, r, render.NewRateLimited("contact submission rate limit exceeded"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// clientIP extracts the source IP from the request, stripping the port from
// RemoteAddr. A malformed RemoteAddr falls back to the raw value so a key is
// always produced.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
