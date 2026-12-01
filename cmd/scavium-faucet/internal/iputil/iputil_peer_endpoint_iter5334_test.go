package iputil

import "testing"

func TestRealIP5334MalformedProxyPeerCannotSupplyForwardingIdentity(t *testing.T) {
	for _, remote := range []string{
		"127.0.0.1:", "127.0.0.1:abc", "127.0.0.1:-1", "127.0.0.1:+9",
		"127.0.0.1:65536", "127.0.0.1:080", "127.0.0.1:3.4",
		"[::1]:", "[::1]:-1", "[::1]:65536", "[::1]:garbage",
	} {
		t.Run(remote, func(t *testing.T) {
			r := newRequest(remote, "198.51.100.91", "198.51.100.92")
			trusted := "127.0.0.1"
			if remote[0] == '[' {
				trusted = "::1"
			}
			got := RealIP(r, trusted)
			if got == "198.51.100.91" || got == "198.51.100.92" {
				t.Fatalf("malformed peer %q trusted forwarding: %s", remote, got)
			}
		})
	}
	for _, tc := range []struct{ remote, trusted string }{
		{"127.0.0.1:80", "127.0.0.1"}, {"[::1]:443", "::1"},
		{"127.0.0.1", "127.0.0.1"}, {"[::1]", "::1"},
	} {
		r := newRequest(tc.remote, "198.51.100.91", "")
		if got := RealIP(r, tc.trusted); got != "198.51.100.91" {
			t.Errorf("valid peer %q: got %q", tc.remote, got)
		}
	}
}
