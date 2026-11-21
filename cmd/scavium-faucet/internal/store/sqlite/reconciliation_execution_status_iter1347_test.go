package sqlite

import (
	"github.com/ethereum/go-ethereum/common"
	"testing"
	"time"
)

// Iter1347: terminal success cannot be inferred from confirmation depth
// when the EVM receipt explicitly reports failed execution.
func TestRecordedInspectionRejectsConfirmedFailedExecution1347(t *testing.T) {
	report := &SendingRPCInspection{Evidence: SendingRecoveryEvidence{Classification: SendingUnresolvedJournal, SignedAttemptCount: 1, UnresolvedSignedAttemptCount: 1, UpdatedAt: time.Now().UTC()}}
	report.Chain.BlockHash = common.HexToHash("0x1234")
	report.Chain.BlockNumber = 100
	report.Chain.ReceiptFound = true
	report.Chain.Confirmed = true
	report.Chain.Reverted = false
	report.Chain.Confirmations = 3
	report.Chain.ReceiptStatus = 0
	if err := validateRecordedInspection1310(report); err == nil {
		t.Fatal("confirmed failed EVM execution accepted")
	}
}
