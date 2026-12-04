package sqlite

import (
	"net"
	"strings"
)

// canonicalAbuseSignalIP6160 normalizes only valid literal IP addresses for
// new abuse events. Preserve the old non-IP fallback for adapter/test records;
// other controls decide whether an invalid client IP is acceptable.
func canonicalAbuseSignalIP6160(raw string) string {
	raw = strings.TrimSpace(raw)
	if ip := net.ParseIP(raw); ip != nil {
		return ip.String()
	}
	return raw
}
