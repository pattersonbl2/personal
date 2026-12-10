package clientip

import (
	"net/http/httptest"
	"testing"
)

func TestFrom(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		headers    map[string]string
		want       string
	}{
		{
			name:       "no proxy headers uses RemoteAddr host",
			remoteAddr: "198.51.100.7:51234",
			want:       "198.51.100.7",
		},
		{
			name:       "single XFF entry appended by Google front end",
			remoteAddr: "169.254.1.1:8080",
			headers:    map[string]string{"X-Forwarded-For": "198.51.100.7"},
			want:       "198.51.100.7",
		},
		{
			name:       "client-supplied XFF entries are ignored, last entry wins",
			remoteAddr: "169.254.1.1:8080",
			headers:    map[string]string{"X-Forwarded-For": "203.0.113.9, 10.0.0.1, 198.51.100.7"},
			want:       "198.51.100.7",
		},
		{
			name:       "CF-Connecting-IP is client-controlled here and ignored",
			remoteAddr: "169.254.1.1:8080",
			headers: map[string]string{
				"CF-Connecting-IP": "203.0.113.9",
				"X-Forwarded-For":  "198.51.100.7",
			},
			want: "198.51.100.7",
		},
		{
			name:       "trailing empty XFF entry falls back to RemoteAddr",
			remoteAddr: "198.51.100.7:51234",
			headers:    map[string]string{"X-Forwarded-For": "203.0.113.9, "},
			want:       "198.51.100.7",
		},
		{
			name:       "IPv6 RemoteAddr",
			remoteAddr: "[2001:db8::1]:443",
			want:       "2001:db8::1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			r.RemoteAddr = tt.remoteAddr
			for k, v := range tt.headers {
				r.Header.Set(k, v)
			}
			if got := From(r); got != tt.want {
				t.Fatalf("From() = %q, want %q", got, tt.want)
			}
		})
	}
}
