package iputil

import (
	"net/http/httptest"
	"testing"
)

func TestRealIP5473ReservedForwardedClientCannotReplacePeer(t *testing.T) {
	for _, tc := range []struct{ name, forwarded string }{
		{"ipv4-unspecified", "0.0.0.0"},
		{"ipv6-unspecified", "::"},
		{"ipv4-multicast", "224.0.0.1"},
		{"ipv6-multicast", "ff02::1"},
		{"ipv4-broadcast", "255.255.255.255"},
		{"invalid-chain-prefix", "0.0.0.0, 192.0.2.21"},
		{"invalid-chain-terminal", "192.0.2.21, ff02::1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "http://example.test/", nil)
			r.RemoteAddr = "127.0.0.1:12345"
			r.Header.Set("X-Forwarded-For", tc.forwarded)
			r.Header.Set("X-Real-IP", "192.0.2.99")
			if got := RealIP(r, "127.0.0.1"); got != "127.0.0.1" {
				t.Fatalf("spoofed client %s", got)
			}
		})
	}
	for _, valid := range []string{"192.0.2.21", "2001:db8::23", "10.1.1.1"} {
		r := httptest.NewRequest("GET", "http://example.test/", nil)
		r.RemoteAddr = "127.0.0.1:12345"
		r.Header.Set("X-Forwarded-For", valid)
		if got := RealIP(r, "127.0.0.1"); got != valid {
			t.Fatalf("valid forwarded client %s returned %s", valid, got)
		}
	}
}
