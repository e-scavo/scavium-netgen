package sqlite

import (
	"strings"
	"testing"
	"time"
)

// The read-only recovery API and its direct validator must share a bounded,
// unambiguous identity domain. Invalid evidence is not a pending payout.
func TestSignedJournal5202RecoveryEnvelopeAndIdentityBounds(t *testing.T) {
	for _, tc := range []struct {
		name   string
		claim  string
		signed []byte
		want   string
	}{
		{"oversized envelope", "claim-5202", make([]byte, 128*1024+1), "bounded recovery domain"},
		{"embedded control", "claim-5202\nother", []byte{1}, "invalid signed attempt claim identity"},
		{"embedded unicode space", "claim-5202\u2003other", []byte{1}, "invalid signed attempt claim identity"},
		{"format rune", "claim-5202\u200bother", []byte{1}, "invalid signed attempt claim identity"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateStoredSignedAttempt(UnresolvedSignedAttempt{ClaimID: tc.claim, Signed: tc.signed, PreparedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err=%v, expected %q", err, tc.want)
			}
		})
	}
}
