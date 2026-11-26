package sqlite

import (
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"testing"
)

func TestReconciliation2616RejectsDuplicateOrEmptyClaimsBeforeCommit(t *testing.T) {
	for _, tc := range []struct {
		name    string
		reports []chain.SignedAttemptReport
		reject  bool
	}{
		{"distinct", []chain.SignedAttemptReport{{ClaimID: "one"}, {ClaimID: "two"}}, false},
		{"duplicate", []chain.SignedAttemptReport{{ClaimID: "one"}, {ClaimID: "one"}}, true},
		{"empty", []chain.SignedAttemptReport{{ClaimID: "one"}, {ClaimID: ""}}, true},
		{"blank", []chain.SignedAttemptReport{{ClaimID: "one"}, {ClaimID: " \t "}}, true},
		{"late-error", []chain.SignedAttemptReport{{ClaimID: "one"}, {ClaimID: "two", Err: errors.New("RPC contradictory")}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateUniqueReconciliationReports2616(tc.reports)
			if (err != nil) != tc.reject {
				t.Fatalf("reject=%v err=%v", tc.reject, err)
			}
		})
	}
}

// Iter2619: distinct claims cannot share the same nonzero payout hash.
func TestReconciliation2619RejectsCrossClaimTransactionReuse(t *testing.T) {
	h := common.HexToHash("0x1234")
	cases := []struct {
		name    string
		reports []chain.SignedAttemptReport
		reject  bool
	}{
		{"same-hash", []chain.SignedAttemptReport{{ClaimID: "a", Inspection: chain.SignedAttemptInspection{Hash: h}}, {ClaimID: "b", Inspection: chain.SignedAttemptInspection{Hash: h}}}, true},
		{"zero-hash-unresolved", []chain.SignedAttemptReport{{ClaimID: "a"}, {ClaimID: "b"}}, false},
		{"different-hashes", []chain.SignedAttemptReport{{ClaimID: "a", Inspection: chain.SignedAttemptInspection{Hash: h}}, {ClaimID: "b", Inspection: chain.SignedAttemptInspection{Hash: common.HexToHash("0x5678")}}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateUniqueReconciliationReports2616(tc.reports)
			if (err != nil) != tc.reject {
				t.Fatalf("reject=%v err=%v", tc.reject, err)
			}
		})
	}
}
