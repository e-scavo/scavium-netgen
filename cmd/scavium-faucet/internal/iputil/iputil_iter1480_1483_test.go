package iputil

import "testing"

func TestRealIP1480MalformedXFFNeverBecomesClientIdentity(t *testing.T) {
	cases := []string{"attacker", "unknown", "192.0.2.1:444", "[2001:db8::1]", "192.0.2.999", "192.0.2.1\nspoof", " , 192.0.2.2", "not-ip, 192.0.2.3"}
	for _, xff := range cases {
		t.Run(xff, func(t *testing.T) {
			r := newRequest("127.0.0.1:8080", xff, "")
			if got := RealIP(r, "127.0.0.1"); got != "127.0.0.1" {
				t.Fatalf("malformed first forwarded hop %q accepted as %q", xff, got)
			}
		})
	}
}

func TestRealIP1481ValidatedXRealIPFallback(t *testing.T) {
	cases := []struct{ xff, xri, want string }{
		{"invalid, 198.51.100.2", "198.51.100.3", "198.51.100.3"},
		{"", "invalid", "127.0.0.1"},
		{"", "198.51.100.3, 198.51.100.4", "127.0.0.1"},
		{"", "2001:db8::5", "2001:db8::5"},
		{" 198.51.100.8 , invalid", "198.51.100.9", "198.51.100.8"},
	}
	for _, tc := range cases {
		r := newRequest("127.0.0.1:8080", tc.xff, tc.xri)
		if got := RealIP(r, "127.0.0.1"); got != tc.want {
			t.Errorf("xff=%q xri=%q got=%q want=%q", tc.xff, tc.xri, got, tc.want)
		}
	}
}

func TestRealIP1482UntrustedPeerAndIPv6(t *testing.T) {
	r := newRequest("[2001:db8::9]:8080", "198.51.100.1", "198.51.100.2")
	if got := RealIP(r, "127.0.0.1"); got != "2001:db8::9" {
		t.Fatalf("untrusted IPv6 peer: %q", got)
	}
	if got := RealIP(r, "2001:db8::9"); got != "198.51.100.1" {
		t.Fatalf("trusted IPv6 peer: %q", got)
	}
}

func TestRealIP1483NilRequestAndHeaderSpoof(t *testing.T) {
	if got := RealIP(nil, "127.0.0.1"); got != "" {
		t.Fatalf("nil request: %q", got)
	}
	r := newRequest("198.51.100.8:1234", "192.0.2.8", "192.0.2.9")
	if got := RealIP(r, "127.0.0.1"); got != "198.51.100.8" {
		t.Fatalf("untrusted forwarded spoof: %q", got)
	}
}
