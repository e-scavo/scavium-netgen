// Package iputil provides safe extraction of the real client IP address
// when the service runs behind a trusted reverse proxy (e.g. nginx).
package iputil

import (
	"net"
	"net/http"
	"strings"
)

// RealIP returns the originating client IP address.
//
// Only the immediate upstream proxy may supply forwarded headers. For a
// trusted proxy, the leftmost X-Forwarded-For value takes precedence over
// X-Real-IP, but only if it is a syntactically valid IP address. A malformed
// or empty forwarded address is never returned as a client identity: this is
// important because RemoteIP is also used for abuse controls and auditing.
// If neither header contains a valid address, use the direct peer.
//
// For an untrusted peer, ignore both forwarding headers entirely. This
// intentionally does not implement multi-hop trust or accept hostnames.
func RealIP(r *http.Request, trustedProxy string) string {
	if r == nil {
		return ""
	}
	remoteHost := hostOnly(r.RemoteAddr)
	// Canonicalize the direct peer too: it is used as the identity when no
	// trusted proxy applies and as fallback when forwarded headers are invalid.
	// Preserve non-IP values for compatibility with existing callers.
	if ip := net.ParseIP(remoteHost); ip != nil {
		remoteHost = ip.String()
	}
	if trustedProxy == "" || !sameIP(remoteHost, trustedProxy) {
		return remoteHost
	}
	// Multiple header fields are ambiguous: Header.Get silently takes only
	// the first value. Do not let a client select which forwarding chain is
	// trusted by injecting an extra field upstream of the reverse proxy.
	if len(r.Header.Values("X-Forwarded-For")) > 1 || len(r.Header.Values("X-Real-Ip")) > 1 {
		return remoteHost
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// Do not skip an invalid first hop to a later, attacker-controlled
		// entry. A valid X-Real-IP can still provide a single-hop fallback.
		if idx := strings.IndexByte(xff, ','); idx >= 0 {
			xff = xff[:idx]
		}
		if ip := validatedForwardedIP(xff); ip != "" {
			return ip
		}
	}
	if ip := validatedForwardedIP(r.Header.Get("X-Real-IP")); ip != "" {
		return ip
	}
	return remoteHost
}

func validatedForwardedIP(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || net.ParseIP(raw) == nil {
		return ""
	}
	return net.ParseIP(raw).String()
}

// sameIP only trusts a configured literal IP address, not DNS names or CIDRs.
// Canonical comparison also handles equivalent IPv6 spellings and mapped IPv4.
func sameIP(peer, configured string) bool {
	a := net.ParseIP(peer)
	b := net.ParseIP(configured)
	return a != nil && b != nil && a.Equal(b)
}

// hostOnly returns the host part of a host:port address.
// If the address has no port, it is returned unchanged.
func hostOnly(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return host
}
