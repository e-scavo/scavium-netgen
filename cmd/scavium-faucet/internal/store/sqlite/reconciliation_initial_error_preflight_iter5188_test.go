package sqlite

import (
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// A later failed RPC inspection must not allow earlier terminal receipts to
// commit. Preflight is order-independent; an unresolved receipt without an
// inspection error remains a legitimate pending observation.
func TestReconciliation5188RejectsAnyInitialInspectionError(t *testing.T) {
	sentinel := errors.New("rpc unavailable")
	good := chain.SignedAttemptReport{ClaimID: "good", Inspection: chain.SignedAttemptInspection{
		Hash: common.HexToHash("0x11"), BlockHash: common.HexToHash("0x22"),
		ReceiptEvidenceHash: common.HexToHash("0x33"), ReceiptFound: true,
		Confirmed: true, ReceiptStatus: types.ReceiptStatusSuccessful,
		Confirmations: 3, BlockNumber: 100, GasUsed: 21000,
	}}
	failed := chain.SignedAttemptReport{ClaimID: "failed", Err: sentinel}
	for _, reports := range [][]chain.SignedAttemptReport{{good, failed}, {failed, good}} {
		err := validateReconciliationReports2620(reports, 3)
		if !errors.Is(err, sentinel) {
			t.Fatalf("inspection error lost: %v", err)
		}
	}
	pending := chain.SignedAttemptReport{ClaimID: "pending"}
	if err := validateReconciliationReports2620([]chain.SignedAttemptReport{good, pending}, 3); err != nil {
		t.Fatalf("pending receipt rejected: %v", err)
	}
}
