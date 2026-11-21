package iputil

import "testing"

func TestRealIP1484CanonicalForwardedAddress(t *testing.T) {
	cases := []struct{ header, want string }{
		{"2001:0DB8:0:0:0:0:0:0001", "2001:db8::1"},
		{"::ffff:192.0.2.5", "192.0.2.5"},
		{"192.0.2.5", "192.0.2.5"},
	}
	for _, tc := range cases {
		r := newRequest("127.0.0.1:8080", tc.header, "")
		if got := RealIP(r, "127.0.0.1"); got != tc.want {
			t.Errorf("%q => %q, want %q", tc.header, got, tc.want)
		}
	}
}

func TestRealIP1485EquivalentTrustedProxyLiterals(t *testing.T) {
	cases := []struct{ remote, trusted string }{
		{"[2001:0DB8:0:0:0:0:0:9]:8000", "2001:db8::9"},
		{"[::ffff:127.0.0.1]:8000", "127.0.0.1"},
		{"127.0.0.1:8000", "::ffff:127.0.0.1"},
	}
	for _, tc := range cases {
		r := newRequest(tc.remote, "198.51.100.4", "")
		if got := RealIP(r, tc.trusted); got != "198.51.100.4" {
			t.Errorf("remote=%q trusted=%q => %q", tc.remote, tc.trusted, got)
		}
	}
}

func TestRealIP1486RejectNonLiteralTrustedProxy(t *testing.T) {
	for _, trusted := range []string{"localhost", "127.0.0.0/8", "127.0.0.1:80", ""} {
		r := newRequest("127.0.0.1:8000", "198.51.100.7", "")
		if got := RealIP(r, trusted); got != "127.0.0.1" {
			t.Errorf("trusted=%q => %q", trusted, got)
		}
	}
}

func TestRealIP1487CanonicalXRealIPFallback(t *testing.T) {
	r := newRequest("127.0.0.1:8000", "invalid", "2001:0DB8:0:0:0:0:0:000A")
	if got := RealIP(r, "127.0.0.1"); got != "2001:db8::a" {
		t.Fatalf("got %q", got)
	}
}
