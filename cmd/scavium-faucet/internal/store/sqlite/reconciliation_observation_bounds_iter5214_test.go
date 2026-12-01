package sqlite

import (
	"math"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// The common RPC observation ingestion boundary must reject an unrepresentable
// confirmation depth even before a receipt becomes terminal or is reverted.
func TestRecordedInspection5214ConfirmationBounds(t *testing.T) {
	for _, state := range []struct {
		name                string
		confirmed, reverted bool
		status              uint64
	}{
		{"immature", false, false, 1},
		{"reverted", false, true, 0},
		{"confirmed", true, false, 1},
	} {
		t.Run(state.name, func(t *testing.T) {
			report := &SendingRPCInspection{}
			report.Evidence.Classification = SendingUnresolvedJournal
			report.Evidence.SignedAttemptCount = 1
			report.Evidence.UnresolvedSignedAttemptCount = 1
			report.Evidence.UpdatedAt = time.Now().UTC()
			report.Chain.ReceiptFound = true
			report.Chain.Confirmed = state.confirmed
			report.Chain.Reverted = state.reverted
			report.Chain.ReceiptStatus = state.status
			report.Chain.Confirmations = math.MaxUint64
			report.Chain.BlockHash = common.HexToHash("0x01")
			report.Chain.BlockNumber = 100
			report.Chain.GasUsed = 21000
			report.Chain.ReceiptEvidenceHash = common.HexToHash("0x02")
			if err := validateRecordedInspection1310(report); err == nil {
				t.Fatal("accepted confirmation depth outside SQLite integer domain")
			}
			report.Chain.Confirmations = 3
			if err := validateRecordedInspection1310(report); err != nil {
				t.Fatalf("rejected valid observation: %v", err)
			}
		})
	}
}
