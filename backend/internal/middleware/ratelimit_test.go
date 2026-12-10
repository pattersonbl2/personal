package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A caller must not escape the limit by sending a different spoofed IP header
// on every request. Cloud Run appends the real client IP as the last
// X-Forwarded-For entry; everything before it is client-controlled.
func TestRateLimit_SpoofedHeadersDoNotBypass(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	h := RateLimit(ok, 3, time.Hour)

	var last int
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/resume", nil)
		req.RemoteAddr = "169.254.1.1:8080"
		req.Header.Set("CF-Connecting-IP", fmt.Sprintf("203.0.113.%d", i))
		req.Header.Set("X-Forwarded-For", fmt.Sprintf("192.0.2.%d, 198.51.100.7", i))
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		last = rr.Code
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("5th request from the same real client got %d, want 429", last)
	}
}

func TestRateLimit_DistinctRealClientsAreSeparate(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	h := RateLimit(ok, 1, time.Hour)

	for _, ip := range []string{"198.51.100.7", "198.51.100.8"} {
		req := httptest.NewRequest(http.MethodGet, "/api/resume", nil)
		req.RemoteAddr = "169.254.1.1:8080"
		req.Header.Set("X-Forwarded-For", ip)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("first request from %s got %d, want 200", ip, rr.Code)
		}
	}
}
