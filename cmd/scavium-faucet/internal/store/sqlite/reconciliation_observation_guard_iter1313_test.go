package sqlite

import (
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"time"
)

// A confirmed receipt must have a nonzero canonical confirmation depth.
// This guard prevents contradictory diagnostics from being persisted.
func TestRecordedInspectionConfirmedRequiresDepth1313(t *testing.T) {
	report := SendingRPCInspection{Evidence: SendingRecoveryEvidence{
		Classification: SendingUnresolvedJournal, SignedAttemptCount: 1,
		UnresolvedSignedAttemptCount: 1, UpdatedAt: time.Now().UTC(),
	}}
	report.Chain.ReceiptFound = true
	report.Chain.Confirmed = true
	if err := validateRecordedInspection1310(&report); err == nil {
		t.Fatal("confirmed receipt with zero confirmation depth accepted")
	}
	report.Chain.Confirmations = 1
	report.Chain.BlockHash = common.HexToHash("0x1234")
	report.Chain.BlockNumber = 1
	report.Chain.ReceiptStatus = 1
	report.Chain.GasUsed = 21000
	report.Chain.ReceiptEvidenceHash = common.HexToHash("0x2")
	if err := validateRecordedInspection1310(&report); err != nil {
		t.Fatalf("confirmed receipt with depth rejected: %v", err)
	}
}
