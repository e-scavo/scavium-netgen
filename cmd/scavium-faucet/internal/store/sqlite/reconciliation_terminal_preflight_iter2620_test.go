package sqlite

import (
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func TestReconciliation2620RejectsIncompleteTerminalReceiptBeforeCommit(t *testing.T) {
	h := common.HexToHash("0x1234")
	valid := chain.SignedAttemptInspection{Hash: h, ReceiptFound: true, Confirmed: true, ReceiptStatus: types.ReceiptStatusSuccessful, Confirmations: 3, BlockHash: common.HexToHash("0x55"), ReceiptEvidenceHash: common.HexToHash("0x66"), BlockNumber: 100, GasUsed: 21000}
	cases := []struct {
		name     string
		evidence chain.SignedAttemptInspection
		reject   bool
	}{
		{"complete", valid, false},
		{"missing-hash", func() chain.SignedAttemptInspection { v := valid; v.Hash = common.Hash{}; return v }(), true},
		{"missing-block", func() chain.SignedAttemptInspection { v := valid; v.BlockHash = common.Hash{}; return v }(), true},
		{"missing-evidence", func() chain.SignedAttemptInspection { v := valid; v.ReceiptEvidenceHash = common.Hash{}; return v }(), true},
		{"not-yet-final", func() chain.SignedAttemptInspection { v := valid; v.Confirmations = 2; return v }(), false},
		{"missing-receipt", chain.SignedAttemptInspection{}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			first := valid
			first.Hash = common.HexToHash("0x9999")
			reports := []chain.SignedAttemptReport{{ClaimID: "first", Inspection: first}, {ClaimID: "second", Inspection: tc.evidence}}
			err := validateReconciliationReports2620(reports, 3)
			if (err != nil) != tc.reject {
				t.Fatalf("reject=%v err=%v", tc.reject, err)
			}
		})
	}
}

// Iter2621: ordering must not matter: a malformed terminal receipt anywhere
// in a batch blocks the entire initial preflight. Unresolved receipts are
// allowed, because they do not authorize a payout confirmation.
func TestReconciliation2621TerminalPreflightOrderIndependent(t *testing.T) {
	valid := chain.SignedAttemptInspection{Hash: common.HexToHash("0x11"), ReceiptFound: true, Confirmed: true, ReceiptStatus: types.ReceiptStatusSuccessful, Confirmations: 4, BlockHash: common.HexToHash("0x22"), ReceiptEvidenceHash: common.HexToHash("0x33"), BlockNumber: 100, GasUsed: 21000}
	bad := valid
	bad.Hash = common.HexToHash("0x44")
	bad.ReceiptEvidenceHash = common.Hash{}
	good := chain.SignedAttemptReport{ClaimID: "good", Inspection: valid}
	invalid := chain.SignedAttemptReport{ClaimID: "invalid", Inspection: bad}
	for _, reports := range [][]chain.SignedAttemptReport{{good, invalid}, {invalid, good}} {
		if err := validateReconciliationReports2620(reports, 3); err == nil {
			t.Fatal("malformed terminal evidence accepted")
		}
	}
	pending := chain.SignedAttemptReport{ClaimID: "pending", Inspection: chain.SignedAttemptInspection{}}
	if err := validateReconciliationReports2620([]chain.SignedAttemptReport{good, pending}, 3); err != nil {
		t.Fatalf("pending receipt rejected: %v", err)
	}
}
