package iputil

import (
	"net/http"
	"testing"
)

// A trusted append-only proxy can forward an attacker-controlled X-Real-IP
// alongside its own XFF chain. An invalid XFF must not fall through to the
// attacker-controlled alternative header.
func TestRealIP5425MalformedXFFCannotFallbackToXRealIP(t *testing.T) {
	for _, tc := range []struct{ name, xff, real, want string }{
		{"invalid-single", "not-an-ip", "198.51.100.88", "127.0.0.1"},
		{"invalid-last", "203.0.113.1, invalid", "198.51.100.88", "127.0.0.1"},
		{"invalid-first", "invalid, 203.0.113.1", "198.51.100.88", "127.0.0.1"},
		{"invalid-empty-chain", ",", "198.51.100.88", "127.0.0.1"},
		{"valid-chain-overrides-real", "203.0.113.1, 198.51.100.1", "198.51.100.88", "198.51.100.1"},
		{"no-xff-fallback", "", "198.51.100.88", "198.51.100.88"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRequest("127.0.0.1:33001", tc.xff, tc.real)
			if got := RealIP(r, "127.0.0.1"); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
	r := newRequest("127.0.0.1:33001", "", "198.51.100.88")
	r.Header[http.CanonicalHeaderKey("X-Forwarded-For")] = []string{""}
	if got := RealIP(r, "127.0.0.1"); got != "127.0.0.1" {
		t.Fatalf("explicitly empty XFF fell through to XRealIP: %q", got)
	}
}
