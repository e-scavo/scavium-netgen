package iputil

import (
	"net/http/httptest"
	"testing"
)

// A real accepted TCP peer cannot use source port zero. Custom HTTP adapters
// must not gain the trusted-proxy privilege by fabricating that endpoint.
func TestRealIP5464ZeroPortDoesNotGrantProxyTrust(t *testing.T) {
	for _, tc := range []struct{ remote, trusted, want string }{
		{"127.0.0.1:0", "127.0.0.1", "127.0.0.1"},
		{"[::1]:0", "::1", "::1"},
		{"127.0.0.1:8443", "127.0.0.1", "198.51.100.31"},
		{"[::1]:8443", "::1", "198.51.100.31"},
	} {
		r := httptest.NewRequest("GET", "http://example.test/", nil)
		r.RemoteAddr = tc.remote
		r.Header.Set("X-Forwarded-For", "198.51.100.31")
		if got := RealIP(r, tc.trusted); got != tc.want {
			t.Errorf("remote=%q trusted=%q: got %q want %q", tc.remote, tc.trusted, got, tc.want)
		}
	}
}
