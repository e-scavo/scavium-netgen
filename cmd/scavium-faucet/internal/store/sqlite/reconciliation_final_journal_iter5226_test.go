package sqlite

import (
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"time"
)

func TestFinalRecoveryJournal5226(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	a := UnresolvedSignedAttempt{ClaimID: "a", Nonce: 1, Signed: []byte{1}, PreparedAt: now}
	b := UnresolvedSignedAttempt{ClaimID: "b", Nonce: 2, Signed: []byte{2}, PreparedAt: now}
	original := []UnresolvedSignedAttempt{a, b}
	cases := []struct {
		name      string
		remaining []UnresolvedSignedAttempt
		resolved  map[string]int64
		wantErr   bool
	}{
		{"unchanged", original, nil, false},
		{"resolved", []UnresolvedSignedAttempt{b}, map[string]int64{"a": 5}, false},
		{"substitution", []UnresolvedSignedAttempt{a, {ClaimID: "c", Nonce: 2, Signed: []byte{2}, PreparedAt: now}}, nil, true},
		{"mutated signed envelope", []UnresolvedSignedAttempt{a, {ClaimID: "b", Nonce: 2, Signed: []byte{3}, PreparedAt: now}}, nil, true},
		{"duplicate final", []UnresolvedSignedAttempt{a, a}, nil, true},
		{"resolved still present", original, map[string]int64{"a": 5}, true},
		{"unknown resolved", []UnresolvedSignedAttempt{b}, map[string]int64{"c": 5}, true},
		{"missing without proof", []UnresolvedSignedAttempt{b}, nil, true},
		{"invalid proof", []UnresolvedSignedAttempt{b}, map[string]int64{"a": 0}, true},
		{"duplicate durable proof", nil, map[string]int64{"a": 5, "b": 5}, true},
		{"distinct durable proofs", nil, map[string]int64{"a": 5, "b": 6}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateFinalRecoveryJournal5226(original, tc.remaining, tc.resolved, len(tc.remaining))
			if (err != nil) != tc.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, tc.wantErr)
			}
		})
	}
}

// Iter5246: two distinct claims must never share a transaction hash in the
// original recovery snapshot, even when neither has been resolved yet.
func TestFinalRecoveryJournalDuplicateHash5246(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	hash := common.HexToHash("0x1234")
	a := UnresolvedSignedAttempt{ClaimID: "a", Hash: hash, Signed: []byte{1}, PreparedAt: now}
	b := UnresolvedSignedAttempt{ClaimID: "b", Hash: hash, Signed: []byte{2}, PreparedAt: now}
	if err := validateFinalRecoveryJournal5226([]UnresolvedSignedAttempt{a, b}, []UnresolvedSignedAttempt{a, b}, nil, 2); err == nil {
		t.Fatal("duplicate original transaction hash was accepted")
	}
	b.Hash = common.HexToHash("0x5678")
	if err := validateFinalRecoveryJournal5226([]UnresolvedSignedAttempt{a, b}, []UnresolvedSignedAttempt{a, b}, nil, 2); err != nil {
		t.Fatalf("distinct transaction hashes rejected: %v", err)
	}
}

// Iter5247: distinct advertised hashes must not disguise a duplicated
// signed envelope assigned to two different claims.
func TestFinalRecoveryJournalDuplicateEnvelope5247(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	a := UnresolvedSignedAttempt{ClaimID: "a", Hash: common.HexToHash("0x1234"), Signed: []byte{1, 2, 3}, PreparedAt: now}
	b := UnresolvedSignedAttempt{ClaimID: "b", Hash: common.HexToHash("0x5678"), Signed: []byte{1, 2, 3}, PreparedAt: now}
	if err := validateFinalRecoveryJournal5226([]UnresolvedSignedAttempt{a, b}, []UnresolvedSignedAttempt{a, b}, nil, 2); err == nil {
		t.Fatal("duplicated signed envelope was accepted")
	}
	b.Signed = []byte{4, 5, 6}
	if err := validateFinalRecoveryJournal5226([]UnresolvedSignedAttempt{a, b}, []UnresolvedSignedAttempt{a, b}, nil, 2); err != nil {
		t.Fatalf("distinct signed envelopes rejected: %v", err)
	}
}

// Iter5253: different hashes and signed envelopes must not conceal a
// conflicting EVM nonce owned by another claim in the original snapshot.
func TestFinalRecoveryJournalNonceCollision5253(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	sender := common.HexToAddress("0x1234")
	a := UnresolvedSignedAttempt{ClaimID: "a", Hash: common.HexToHash("0x1111"), Signed: []byte{1}, Sender: sender, ChainID: 31337, Nonce: 9, PreparedAt: now}
	b := UnresolvedSignedAttempt{ClaimID: "b", Hash: common.HexToHash("0x2222"), Signed: []byte{2}, Sender: sender, ChainID: 31337, Nonce: 9, PreparedAt: now}
	check := func(wantErr bool) {
		t.Helper()
		err := validateFinalRecoveryJournal5226([]UnresolvedSignedAttempt{a, b}, []UnresolvedSignedAttempt{a, b}, nil, 2)
		if (err != nil) != wantErr {
			t.Fatalf("err=%v wantErr=%v", err, wantErr)
		}
	}
	check(true)
	b.Nonce = 10
	check(false)
	b.Nonce = 9
	b.ChainID = 1
	check(false)
	b.ChainID = 31337
	b.Sender = common.HexToAddress("0x5678")
	check(false)
}
