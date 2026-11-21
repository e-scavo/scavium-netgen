package sqlite

import (
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// A missing receipt cannot have canonical confirmation depth. Rejecting this
// before INSERT prevents misleading durable recovery evidence.
func TestRecordedInspectionMissingReceiptCannotHaveConfirmations1312(t *testing.T) {
	report := SendingRPCInspection{Evidence: SendingRecoveryEvidence{
		Classification: SendingUnresolvedJournal, SignedAttemptCount: 1,
		UnresolvedSignedAttemptCount: 1, UpdatedAt: time.Now().UTC(),
	}}
	report.Chain.Confirmations = 5
	if err := validateRecordedInspection1310(&report); err == nil {
		t.Fatal("missing receipt with nonzero confirmations accepted")
	}
	report.Chain.ReceiptFound = true
	report.Chain.BlockHash = common.HexToHash("0x1")
	report.Chain.BlockNumber = 100
	if err := validateRecordedInspection1310(&report); err != nil {
		t.Fatalf("receipt with confirmations rejected: %v", err)
	}
}
