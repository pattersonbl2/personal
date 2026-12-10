// Package clientip resolves the caller's IP address for rate limiting and logs.
//
// The API runs on Cloud Run behind Google's front end, which appends the real
// client IP as the LAST entry of X-Forwarded-For. Every earlier entry, and
// headers such as CF-Connecting-IP, are whatever the client chose to send
// (api.ark31.info is not proxied by Cloudflare), so they are never trusted.
package clientip

import (
	"net"
	"net/http"
	"strings"
)

// From returns the client IP for r.
func From(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if last := strings.TrimSpace(parts[len(parts)-1]); last != "" {
			return last
		}
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}
