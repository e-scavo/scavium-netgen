package sqlite

import (
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// A failed EVM receipt cannot be silently classified as pending when the
// provider returns contradictory terminal flags. Reject the entire snapshot
// before any earlier successful claim can be committed.
func TestReconciliation5190FailedReceiptRequiresRevertedFlag(t *testing.T) {
	good := chain.SignedAttemptReport{ClaimID: "good", Inspection: chain.SignedAttemptInspection{
		Hash: common.HexToHash("0x11"), BlockHash: common.HexToHash("0x22"), ReceiptEvidenceHash: common.HexToHash("0x33"),
		ReceiptFound: true, Confirmed: true, ReceiptStatus: types.ReceiptStatusSuccessful, Confirmations: 3, BlockNumber: 100, GasUsed: 21000,
	}}
	bad := chain.SignedAttemptReport{ClaimID: "bad", Inspection: chain.SignedAttemptInspection{
		Hash: common.HexToHash("0x44"), ReceiptFound: true, ReceiptStatus: types.ReceiptStatusFailed,
	}}
	for _, batch := range [][]chain.SignedAttemptReport{{good, bad}, {bad, good}} {
		err := validateReconciliationReports2620(batch, 3)
		if err == nil || !strings.Contains(err.Error(), "failed receipt without reverted") {
			t.Fatalf("contradictory failed receipt accepted: %v", err)
		}
	}
	bad.Inspection.Reverted = true
	if err := validateReconciliationReports2620([]chain.SignedAttemptReport{good, bad}, 3); err != nil {
		t.Fatalf("legitimate reverted receipt rejected: %v", err)
	}
}
