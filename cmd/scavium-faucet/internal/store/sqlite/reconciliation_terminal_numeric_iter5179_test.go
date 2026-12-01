package sqlite

import (
	"math"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// A malformed later terminal receipt must fail the entire batch before any
// earlier claim is durably resolved. A nonfinal receipt remains unresolved.
func TestReconciliation5179PreflightTerminalNumericEvidence(t *testing.T) {
	valid := chain.SignedAttemptInspection{Hash: common.HexToHash("0x11"), BlockHash: common.HexToHash("0x22"), ReceiptEvidenceHash: common.HexToHash("0x33"), ReceiptFound: true, Confirmed: true, ReceiptStatus: types.ReceiptStatusSuccessful, Confirmations: 3, BlockNumber: 100, GasUsed: 21000}
	cases := []struct {
		name   string
		mutate func(*chain.SignedAttemptInspection)
	}{
		{"zero-block", func(v *chain.SignedAttemptInspection) { v.BlockNumber = 0 }},
		{"oversized-block", func(v *chain.SignedAttemptInspection) { v.BlockNumber = math.MaxInt64 + 1 }},
		{"zero-gas", func(v *chain.SignedAttemptInspection) { v.GasUsed = 0 }},
		{"low-gas", func(v *chain.SignedAttemptInspection) { v.GasUsed = 20999 }},
		{"oversized-gas", func(v *chain.SignedAttemptInspection) { v.GasUsed = math.MaxInt64 + 1 }},
		{"oversized-confirmations", func(v *chain.SignedAttemptInspection) { v.Confirmations = math.MaxInt64 + 1 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bad := valid
			bad.Hash = common.HexToHash("0x44")
			tc.mutate(&bad)
			for _, reports := range [][]chain.SignedAttemptReport{
				{{ClaimID: "good", Inspection: valid}, {ClaimID: "bad", Inspection: bad}},
				{{ClaimID: "bad", Inspection: bad}, {ClaimID: "good", Inspection: valid}},
			} {
				if err := validateReconciliationReports2620(reports, 3); err == nil {
					t.Fatal("malformed terminal evidence passed precommit preflight")
				}
			}
		})
	}
	if err := validateReconciliationReports2620([]chain.SignedAttemptReport{{ClaimID: "good", Inspection: valid}}, 3); err != nil {
		t.Fatalf("valid terminal receipt: %v", err)
	}
	pending := valid
	pending.Confirmed = false
	pending.Confirmations = 2
	pending.GasUsed = 0
	if err := validateReconciliationReports2620([]chain.SignedAttemptReport{{ClaimID: "pending", Inspection: pending}}, 3); err != nil {
		t.Fatalf("nonfinal evidence must remain pending: %v", err)
	}
}
