package router

import (
	"encoding/json"
	"math"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"sync"
	"time"
)

const (
	rateLimitBurst       = 10
	rateLimitPerSecond   = 1.0
	rateLimitIdleTimeout = 5 * time.Minute
	rateLimitCleanup     = time.Minute
	rateLimitMaxClients  = 10000
)

type clientBucket struct {
	tokens   float64
	lastSeen time.Time
}

type clientRateLimiter struct {
	mu          sync.Mutex
	clients     map[netip.Addr]clientBucket
	nextCleanup time.Time
	maxClients  int
}

func newClientRateLimiter(maxClients int) *clientRateLimiter {
	return &clientRateLimiter{clients: make(map[netip.Addr]clientBucket), maxClients: maxClients}
}

// allow returns the wait until a token is available, or full if the client table is full.
func (l *clientRateLimiter) allow(ip netip.Addr, now time.Time) (wait time.Duration, full bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !now.Before(l.nextCleanup) {
		for clientIP, bucket := range l.clients {
			if now.Sub(bucket.lastSeen) >= rateLimitIdleTimeout {
				delete(l.clients, clientIP)
			}
		}
		l.nextCleanup = now.Add(rateLimitCleanup)
	}

	bucket, exists := l.clients[ip]
	if !exists {
		if len(l.clients) >= l.maxClients {
			return 0, true
		}
		bucket = clientBucket{tokens: rateLimitBurst, lastSeen: now}
	}
	elapsed := now.Sub(bucket.lastSeen).Seconds()
	if elapsed > 0 {
		bucket.tokens = math.Min(rateLimitBurst, bucket.tokens+elapsed*rateLimitPerSecond)
	}
	bucket.lastSeen = now
	if bucket.tokens >= 1 {
		bucket.tokens--
		l.clients[ip] = bucket
		return 0, false
	}
	l.clients[ip] = bucket
	return time.Duration(math.Ceil((1 - bucket.tokens) / rateLimitPerSecond * float64(time.Second))), false
}

func (l *clientRateLimiter) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			writeRateLimitError(w, http.StatusBadRequest, "invalid client address")
			return
		}
		ip, err := netip.ParseAddr(host)
		if err != nil {
			writeRateLimitError(w, http.StatusBadRequest, "invalid client address")
			return
		}
		ip = ip.Unmap().WithZone("")

		wait, full := l.allow(ip, time.Now())
		if full {
			w.Header().Set("Retry-After", strconv.Itoa(int(rateLimitCleanup.Seconds())))
			writeRateLimitError(w, http.StatusServiceUnavailable, "rate limiter capacity reached")
			return
		}
		if wait > 0 {
			seconds := int(math.Ceil(wait.Seconds()))
			w.Header().Set("Retry-After", strconv.Itoa(seconds))
			writeRateLimitError(w, http.StatusTooManyRequests, "rate limit exceeded")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeRateLimitError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
