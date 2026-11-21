package iputil

import (
	"net/http"
	"testing"
)

// Iter1488: a direct IPv6 peer and its mapped IPv4 form must have one identity.
func TestRealIPIter1488CanonicalDirectPeer(t *testing.T) {
	for _, tc := range []struct{ remote, want string }{
		{"[2001:0db8:0:0:0:0:0:7]:443", "2001:db8::7"},
		{"[::ffff:192.0.2.9]:443", "192.0.2.9"},
		{"192.0.2.9:443", "192.0.2.9"},
	} {
		r := newRequest(tc.remote, "203.0.113.1", "203.0.113.2")
		if got := RealIP(r, ""); got != tc.want {
			t.Errorf("%s: got %q want %q", tc.remote, got, tc.want)
		}
	}
}

// Iter1489: even when trusted, duplicated XFF fields are not a single chain.
func TestRealIPIter1489DuplicateXFFFailsClosed(t *testing.T) {
	r := newRequest("127.0.0.1:1234", "198.51.100.1", "198.51.100.2")
	r.Header.Add("X-Forwarded-For", "198.51.100.3")
	if got := RealIP(r, "127.0.0.1"); got != "127.0.0.1" {
		t.Fatalf("got %q", got)
	}
}

// Iter1490: duplicate X-Real-IP cannot bypass ambiguous XFF handling.
func TestRealIPIter1490DuplicateXRealIPFailsClosed(t *testing.T) {
	r := newRequest("127.0.0.1:1234", "198.51.100.1", "198.51.100.2")
	r.Header.Add("X-Real-IP", "198.51.100.3")
	if got := RealIP(r, "127.0.0.1"); got != "127.0.0.1" {
		t.Fatalf("got %q", got)
	}
}

// Iter1491: untrusted peers ignore duplicates, and ordinary trusted chains work.
func TestRealIPIter1491DuplicateHeadersTrustBoundary(t *testing.T) {
	r := newRequest("[2001:0db8::1]:5555", "198.51.100.1, 10.0.0.1", "198.51.100.2")
	r.Header.Add("X-Forwarded-For", "198.51.100.3")
	if got := RealIP(r, "127.0.0.1"); got != "2001:db8::1" {
		t.Fatalf("untrusted: %q", got)
	}
	r = newRequest("127.0.0.1:5555", "198.51.100.1, 10.0.0.1", "198.51.100.2")
	if got := RealIP(r, "127.0.0.1"); got != "198.51.100.1" {
		t.Fatalf("trusted: %q", got)
	}
	r.Header = make(http.Header)
	if got := RealIP(r, "127.0.0.1"); got != "127.0.0.1" {
		t.Fatalf("no headers: %q", got)
	}
}
