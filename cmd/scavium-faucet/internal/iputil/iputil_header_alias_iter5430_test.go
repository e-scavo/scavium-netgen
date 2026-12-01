package iputil

import (
	"net/http"
	"testing"
)

func TestRealIP5430RejectsCaseVariantForwardingFields(t *testing.T) {
	for _, tc := range []struct {
		name   string
		header http.Header
		want   string
	}{
		{"canonical-only", http.Header{"X-Forwarded-For": {"198.51.100.1"}}, "198.51.100.1"},
		{"lowercase-only", http.Header{"x-forwarded-for": {"198.51.100.2"}}, "198.51.100.2"},
		{"two-spellings-xff", http.Header{"X-Forwarded-For": {"198.51.100.1"}, "x-forwarded-for": {"198.51.100.2"}}, "127.0.0.1"},
		{"two-spellings-real", http.Header{"X-Real-Ip": {"198.51.100.1"}, "x-real-ip": {"198.51.100.2"}}, "127.0.0.1"},
		{"invalid-real-alias-does-not-override-xff", http.Header{"X-Forwarded-For": {"198.51.100.1"}, "X-Real-Ip": {"198.51.100.2"}, "x-real-ip": {"198.51.100.3"}}, "127.0.0.1"},
		{"untrusted-peer-ignore-fields", http.Header{"X-Forwarded-For": {"198.51.100.1"}, "x-forwarded-for": {"198.51.100.2"}}, "127.0.0.2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &http.Request{RemoteAddr: "127.0.0.1:8080", Header: tc.header}
			if tc.name == "untrusted-peer-ignore-fields" {
				r.RemoteAddr = "127.0.0.2:8080"
			}
			if got := RealIP(r, "127.0.0.1"); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}
