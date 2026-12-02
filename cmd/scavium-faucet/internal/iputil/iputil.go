// Package iputil provides safe extraction of the real client IP address
// when the service runs behind a trusted reverse proxy (e.g. nginx).
package iputil

import (
	"net"
	"net/http"
	"strconv"
	"strings"
)

// RealIP returns the originating client IP address.
//
// Only the immediate upstream proxy may supply forwarded headers. For a
// trusted proxy, the rightmost X-Forwarded-For value is the immediately
// observed upstream client. Earlier entries can be supplied by an untrusted
// client when the trusted proxy appends to rather than replaces the header.
// The rightmost value takes precedence over X-Real-IP when it is valid. A malformed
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
	// Iter5334: a malformed peer endpoint must never become a trusted proxy
	// merely because hostOnly extracted a matching host from it. This matters
	// for requests injected by alternate HTTP adapters in front of this API.
	if trustedProxy == "" || !validPeerEndpoint5334(r.RemoteAddr) || !sameIP(remoteHost, trustedProxy) {
		return remoteHost
	}
	// Multiple header fields are ambiguous: Header.Get silently takes only
	// the first value. Do not let a client select which forwarding chain is
	// trusted by injecting an extra field upstream of the reverse proxy.
	// Iter5430: Header.Values canonicalizes the lookup name, but a custom
	// HTTP adapter may supply noncanonical map keys (e.g. "x-forwarded-for")
	// alongside canonical ones. Count every spelling case-insensitively so
	// ambiguous forwarding identities are never silently selected.
	xff, hasXFF, validXFF := singleForwardedHeader5430(r.Header, "X-Forwarded-For")
	realIP, _, validRealIP := singleForwardedHeader5430(r.Header, "X-Real-IP")
	if !validXFF || !validRealIP {
		return remoteHost
	}
	// Iter5425: the presence of XFF is authoritative for the trusted proxy.
	// Never fall through to X-Real-IP when an explicitly supplied XFF value
	// is empty or invalid: it can be a separate, client-controlled header.
	if hasXFF {
		// Iter5415: the configured trust model is exactly one proxy. When
		// it appends XFF, the rightmost element is the client the proxy
		// actually observed; leftmost elements may be client-controlled.
		// A malformed terminal hop makes the chain untrustworthy. Never
		// substitute X-Real-IP after a malformed multi-hop chain.
		if strings.Contains(xff, ",") {
			// Validate *every* element, not just the rightmost. An invalid
			// prefix must not be silently skipped to a syntactically valid
			// successor (legacy malformed-chain safety contract).
			parts := strings.Split(xff, ",")
			for _, part := range parts {
				if validatedForwardedIP(part) == "" {
					return remoteHost
				}
			}
			return validatedForwardedIP(parts[len(parts)-1])
		}
		if ip := validatedForwardedIP(xff); ip != "" {
			return ip
		}
		return remoteHost
	}
	if ip := validatedForwardedIP(realIP); ip != "" {
		return ip
	}
	return remoteHost
}

// singleForwardedHeader5430 returns exactly one field occurrence across all
// case variants; it does not depend on http.Header's canonical map keys.
func singleForwardedHeader5430(h http.Header, name string) (value string, present bool, valid bool) {
	valid = true
	for key, values := range h {
		if !strings.EqualFold(key, name) {
			continue
		}
		if present || len(values) != 1 {
			return "", true, false
		}
		present = true
		value = values[0]
	}
	return value, present, valid
}

func validatedForwardedIP(raw string) string {
	raw = strings.TrimSpace(raw)
	ip := net.ParseIP(raw)
	if ip == nil || ip.IsUnspecified() || ip.IsMulticast() {
		// 5473: these are not usable client source addresses. Accepting
		// them from forwarding headers lets a forged upstream identity
		// become an abuse-control/audit key instead of the direct peer.
		return ""
	}
	if v4 := ip.To4(); v4 != nil && v4[0] == 255 && v4[1] == 255 && v4[2] == 255 && v4[3] == 255 {
		return "" // limited IPv4 broadcast
	}
	return ip.String()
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
		// Iter5297: some tests and upstream adapters provide a bracketed IPv6
		// literal without a port. Brackets delimit an address, but are not part
		// of the IP identity used to authenticate the immediate proxy.
		if strings.HasPrefix(addr, "[") && strings.HasSuffix(addr, "]") {
			candidate := addr[1 : len(addr)-1]
			if net.ParseIP(candidate) != nil {
				return candidate
			}
		}
		return addr
	}
	return host
}

// validPeerEndpoint5334 allows a literal address without a port for the
// historical internal adapters, or a well-formed TCP host:port endpoint.
// A malformed or ambiguous port must not grant authority to forwarded headers.
func validPeerEndpoint5334(addr string) bool {
	if net.ParseIP(addr) != nil {
		return true
	}
	if strings.HasPrefix(addr, "[") && strings.HasSuffix(addr, "]") && net.ParseIP(addr[1:len(addr)-1]) != nil {
		return true
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil || net.ParseIP(host) == nil || port == "" {
		return false
	}
	if len(port) > 1 && port[0] == '0' {
		return false
	}
	for _, c := range port {
		if c < '0' || c > '9' {
			return false
		}
	}
	n, err := strconv.Atoi(port)
	// 5464: port zero is not a valid accepted TCP peer port. In-process
	// adapters can fabricate RemoteAddr; do not grant them forwarded-header
	// trust when they present a non-connectable endpoint.
	return err == nil && n > 0 && n <= 65535
}
