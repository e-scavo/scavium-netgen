package domain

import (
	"strings"
	"unicode"
)

// ValidTokenDisableActor5082 is the shared audit-identity policy for both
// persistent and fallback revocations. In particular, invisible formatting
// controls and Unicode line separators must not enter audit identities.
func ValidTokenDisableActor5082(actor string) bool {
	if strings.TrimSpace(actor) == "" {
		return false
	}
	for _, c := range actor {
		if unicode.IsControl(c) || unicode.Is(unicode.Cf, c) || c == '\u2028' || c == '\u2029' {
			return false
		}
	}
	return true
}

// ValidTokenDisableID5082 preserves the historical identifier namespace,
// including non-ASCII identifiers, while rejecting ambiguous control and
// invisible formatting characters in audit targets and durable request hashes.
func ValidTokenDisableID5082(id string) bool {
	return id != "" && id == strings.TrimSpace(id) && ValidTokenDisableActor5082(id)
}
