package middleware

import (
	"log"
	"net/http"
	"sync"
	"time"

	"ark31/backend/internal/clientip"
)

// RateLimit returns a handler that limits requests per IP.
// limit = max requests allowed, window = time window (e.g. time.Hour).
func RateLimit(next http.Handler, limit int, window time.Duration) http.Handler {
	mu := sync.Mutex{}
	ips := make(map[string][]time.Time)

	// Periodic cleanup to prevent unbounded memory growth
	go func() {
		for {
			time.Sleep(window)
			mu.Lock()
			cutoff := time.Now().Add(-window)
			for ip, times := range ips {
				var recent []time.Time
				for _, t := range times {
					if t.After(cutoff) {
						recent = append(recent, t)
					}
				}
				if len(recent) == 0 {
					delete(ips, ip)
				} else {
					ips[ip] = recent
				}
			}
			mu.Unlock()
		}
	}()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientip.From(r)

		mu.Lock()
		now := time.Now()
		cutoff := now.Add(-window)
		times := ips[ip]

		// Drop requests older than window
		var recent []time.Time
		for _, t := range times {
			if t.After(cutoff) {
				recent = append(recent, t)
			}
		}

		if len(recent) >= limit {
			mu.Unlock()
			log.Printf("ratelimit: reject reason=rate detail=limit_exceeded ip=%s path=%s", ip, r.URL.Path)
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return
		}

		ips[ip] = append(recent, now)
		mu.Unlock()

		next.ServeHTTP(w, r)
	})
}
