package sqlite

import (
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

// TestRecovery3394 validates the entire persisted journal snapshot before any
// network call or partial confirmation. Malformed opaque claim keys must not
// bypass the stricter single-claim reconciliation checks.
func TestRecovery3394RejectsMalformedJournalClaimIdentity(t *testing.T) {
	a := UnresolvedSignedAttempt{ClaimID: "valid-a", Hash: common.HexToHash("0xa1"), Sender: common.HexToAddress("0xa1"), ChainID: 31337, Nonce: 1}
	b := UnresolvedSignedAttempt{ClaimID: "valid-b", Hash: common.HexToHash("0xb1"), Sender: common.HexToAddress("0xb1"), ChainID: 31337, Nonce: 2}
	if err := validateRecoverySnapshotIdentity2629([]UnresolvedSignedAttempt{a, b}); err != nil {
		t.Fatalf("valid journal: %v", err)
	}
	invalid := []string{"", " ", " bad", "bad ", "bad\tkey", "bad\nkey", "bad\u200bkey", "bad\ufffdkey", string([]byte{0xff, 0xfe})}
	for _, id := range invalid {
		t.Run("invalid-"+string([]byte{byte(len(id))}), func(t *testing.T) {
			bad := b
			bad.ClaimID = id
			for _, order := range [][]UnresolvedSignedAttempt{{a, bad}, {bad, a}} {
				if err := validateRecoverySnapshotIdentity2629(order); err == nil {
					t.Fatalf("accepted malformed journal identity %q", id)
				}
			}
		})
	}
}
