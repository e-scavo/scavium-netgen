package sqlite

import (
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestRecoverySnapshotIdentity2629(t *testing.T) {
	a := UnresolvedSignedAttempt{ClaimID: "one", Hash: common.HexToHash("0x01"), Sender: common.HexToAddress("0x01"), ChainID: 31337, Nonce: 7}
	b := UnresolvedSignedAttempt{ClaimID: "two", Hash: common.HexToHash("0x02"), Sender: common.HexToAddress("0x01"), ChainID: 31337, Nonce: 8}
	if err := validateRecoverySnapshotIdentity2629([]UnresolvedSignedAttempt{a, b}); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		mutate func(*UnresolvedSignedAttempt)
		want   string
	}{
		{"blank claim", func(x *UnresolvedSignedAttempt) { x.ClaimID = "  " }, "invalid claim identity in signed journal"},
		{"same hash", func(x *UnresolvedSignedAttempt) { x.Hash = a.Hash }, "duplicate signed transaction hash"},
		{"same nonce", func(x *UnresolvedSignedAttempt) { x.Nonce = a.Nonce }, "duplicate signed nonce"},
		{"same claim", func(x *UnresolvedSignedAttempt) { x.ClaimID = a.ClaimID }, "duplicate signed journal claim"},
		{"empty hash", func(x *UnresolvedSignedAttempt) { x.Hash = common.Hash{} }, "empty signed transaction hash"},
		{"invalid chain", func(x *UnresolvedSignedAttempt) { x.ChainID = 0 }, "invalid signed sender or chain"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := b
			tc.mutate(&c)
			err := validateRecoverySnapshotIdentity2629([]UnresolvedSignedAttempt{a, c})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v want %s", err, tc.want)
			}
		})
	}
}

// Iter2630: nonce uniqueness is scoped to sender AND chain. Separate
// senders/chains may legitimately use the same nonce and must not be blocked.
func TestRecoverySnapshotNonceScope2630(t *testing.T) {
	a := UnresolvedSignedAttempt{ClaimID: "a", Hash: common.HexToHash("0xa1"), Sender: common.HexToAddress("0xa1"), ChainID: 1, Nonce: 9}
	b := UnresolvedSignedAttempt{ClaimID: "b", Hash: common.HexToHash("0xb1"), Sender: common.HexToAddress("0xb1"), ChainID: 1, Nonce: 9}
	c := UnresolvedSignedAttempt{ClaimID: "c", Hash: common.HexToHash("0xc1"), Sender: common.HexToAddress("0xa1"), ChainID: 2, Nonce: 9}
	if err := validateRecoverySnapshotIdentity2629([]UnresolvedSignedAttempt{a, b, c}); err != nil {
		t.Fatalf("independent nonce scopes rejected: %v", err)
	}
}

// Iter5249: identical signed bytes under different advertised hashes must be
// rejected by the pre-RPC gate; distinct envelopes remain valid.
func TestRecoverySnapshotDuplicateEnvelope5249(t *testing.T) {
	a := UnresolvedSignedAttempt{ClaimID: "one", Hash: common.HexToHash("0xa1"), Sender: common.HexToAddress("0xa1"), ChainID: 31337, Nonce: 1, Signed: []byte{1, 2, 3}}
	b := UnresolvedSignedAttempt{ClaimID: "two", Hash: common.HexToHash("0xb2"), Sender: common.HexToAddress("0xa1"), ChainID: 31337, Nonce: 2, Signed: []byte{1, 2, 3}}
	if err := validateRecoverySnapshotIdentity2629([]UnresolvedSignedAttempt{a, b}); err == nil || !strings.Contains(err.Error(), "duplicate signed transaction envelope") {
		t.Fatalf("duplicate envelope accepted: %v", err)
	}
	b.Signed = []byte{4, 5, 6}
	if err := validateRecoverySnapshotIdentity2629([]UnresolvedSignedAttempt{a, b}); err != nil {
		t.Fatalf("distinct envelope rejected: %v", err)
	}
}

// Iter5250: signed envelope uniqueness is global to the recovery snapshot,
// regardless of sender, chain or nonce, and must not reject empty test fixtures.
func TestRecoverySnapshotEnvelopeScope5250(t *testing.T) {
	a := UnresolvedSignedAttempt{ClaimID: "one", Hash: common.HexToHash("0xa1"), Sender: common.HexToAddress("0xa1"), ChainID: 1, Nonce: 1, Signed: []byte{9, 8, 7}}
	b := UnresolvedSignedAttempt{ClaimID: "two", Hash: common.HexToHash("0xb2"), Sender: common.HexToAddress("0xb2"), ChainID: 2, Nonce: 1, Signed: []byte{9, 8, 7}}
	if err := validateRecoverySnapshotIdentity2629([]UnresolvedSignedAttempt{a, b}); err == nil {
		t.Fatal("cross-chain duplicate envelope accepted")
	}
	b.Signed = []byte{7, 8, 9}
	if err := validateRecoverySnapshotIdentity2629([]UnresolvedSignedAttempt{a, b}); err != nil {
		t.Fatalf("independent signed envelopes rejected: %v", err)
	}
	a.Signed = nil
	b.Signed = nil
	if err := validateRecoverySnapshotIdentity2629([]UnresolvedSignedAttempt{a, b}); err != nil {
		t.Fatalf("legacy empty-envelope fixtures rejected: %v", err)
	}
}
