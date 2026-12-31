package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
	"golang.org/x/time/rate"
)

// clientLimiter stores a rate limiter and the last seen timestamp.
type clientLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// limiterStore holds per‑IP limiters with a cleanup goroutine.
type limiterStore struct {
	mu        sync.Mutex
	clients   map[string]*clientLimiter
	rps       float64
	burst     int
	cleanupIn time.Duration
}

// newLimiterStore creates a store with the given rate parameters.
func newLimiterStore(rps float64, burst int) *limiterStore {
	ls := &limiterStore{
		clients:   make(map[string]*clientLimiter),
		rps:       rps,
		burst:     burst,
		cleanupIn: time.Minute,
	}
	go ls.cleanupExpiredClients()
	return ls
}

// getLimiter returns the limiter for the given IP, creating one if needed.
func (ls *limiterStore) getLimiter(ip string) *rate.Limiter {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	if cl, exists := ls.clients[ip]; exists {
		cl.lastSeen = time.Now()
		return cl.limiter
	}
	lim := rate.NewLimiter(rate.Limit(ls.rps), ls.burst)
	ls.clients[ip] = &clientLimiter{
		limiter:  lim,
		lastSeen: time.Now(),
	}
	return lim
}

// cleanupExpiredClients removes entries that haven't been seen for cleanupIn duration.
func (ls *limiterStore) cleanupExpiredClients() {
	for {
		time.Sleep(ls.cleanupIn)
		ls.mu.Lock()
		for ip, cl := range ls.clients {
			if time.Since(cl.lastSeen) > ls.cleanupIn {
				delete(ls.clients, ip)
			}
		}
		ls.mu.Unlock()
	}
}

// RateLimiter returns a middleware that limits requests per client IP.
func RateLimiter(rps float64, burst int) func(http.Handler) http.Handler {
	store := newLimiterStore(rps, burst)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := clientIP(r)
			limiter := store.getLimiter(ip)

			if !limiter.Allow() {
				logrus.WithFields(logrus.Fields{
					"client_ip": ip,
				}).Warn("rate limit exceeded")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":"rate limit exceeded"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// clientIP extracts the real IP address from the request, respecting X-Forwarded-For.
func clientIP(r *http.Request) string {
	// Check X-Forwarded-For header first
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For may contain multiple IPs, the first is the client.
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
// cleaner this way
	}
	// Fallback to RemoteAddr
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr // return as‑is if parsing fails
	}
	return host
}