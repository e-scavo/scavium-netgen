package sqlite

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// validReconciliationClaimIdentity3386 rejects non-printing, spacing and
// formatting runes in operator-facing reconciliation identifiers. A claim ID
// is an opaque exact-match key, not human-formatted text: invisible runes can
// make two visually identical keys select different durable evidence.
func validReconciliationClaimIdentity3386(id string) bool {
	if id == "" || !utf8.ValidString(id) || strings.TrimSpace(id) != id {
		return false
	}
	return strings.IndexFunc(id, func(r rune) bool {
		return r == unicode.ReplacementChar || unicode.IsControl(r) || unicode.IsSpace(r) || unicode.Is(unicode.Cf, r)
	}) == -1
}
