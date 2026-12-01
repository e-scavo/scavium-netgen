package iputil

import "testing"

// A client can supply the left edge of an XFF header when nginx uses
// proxy_add_x_forwarded_for. The one configured trusted proxy directly
// observes the terminal hop; do not allow the spoofed prefix to define
// rate-limit, registration or audit identity.
func TestRealIP5415OneTrustedProxyTerminalHop(t *testing.T) {
	for _, tc := range []struct{ name, remote, trusted, xff, real, want string }{
		{"spoofed-prefix", "127.0.0.1:8443", "127.0.0.1", "192.0.2.9, 198.51.100.31", "192.0.2.9", "198.51.100.31"},
		{"three-hops", "127.0.0.1:8443", "127.0.0.1", "192.0.2.9, 203.0.113.6, 198.51.100.31", "", "198.51.100.31"},
		{"single-ip", "127.0.0.1:8443", "127.0.0.1", "198.51.100.31", "", "198.51.100.31"},
		{"ipv6-terminal", "127.0.0.1:8443", "127.0.0.1", "192.0.2.9, 2001:0DB8::9", "", "2001:db8::9"},
		{"mapped-terminal", "127.0.0.1:8443", "127.0.0.1", "192.0.2.9, ::ffff:198.51.100.31", "", "198.51.100.31"},
		{"malformed-last-fails-closed", "127.0.0.1:8443", "127.0.0.1", "192.0.2.9, unknown", "192.0.2.9", "127.0.0.1"},
		{"empty-last-fails-closed", "127.0.0.1:8443", "127.0.0.1", "192.0.2.9, ", "192.0.2.9", "127.0.0.1"},
		{"untrusted-peer", "203.0.113.1:60000", "127.0.0.1", "192.0.2.9, 198.51.100.31", "", "203.0.113.1"},
		{"malformed-one-hop-xreal-rejected-5425", "127.0.0.1:8443", "127.0.0.1", "unknown", "198.51.100.31", "127.0.0.1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRequest(tc.remote, tc.xff, tc.real)
			if got := RealIP(r, tc.trusted); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}
