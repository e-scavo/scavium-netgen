package sqlite

import (
	"github.com/ethereum/go-ethereum/common"
	"testing"
	"time"
)

func TestRecordedInspectionMutuallyExclusiveTerminal1341(t *testing.T) {
	base := SendingRPCInspection{Evidence: SendingRecoveryEvidence{
		Classification: SendingUnresolvedJournal, SignedAttemptCount: 1,
		UnresolvedSignedAttemptCount: 1, UpdatedAt: time.Now().UTC(),
	}}
	base.Chain.ReceiptFound = true
	base.Chain.BlockHash = common.HexToHash("0x1234")
	base.Chain.BlockNumber = 42
	base.Chain.Confirmations = 3
	base.Chain.Confirmed = true
	base.Chain.ReceiptStatus = 1
	base.Chain.GasUsed = 21000
	base.Chain.ReceiptEvidenceHash = common.HexToHash("0x2")
	if err := validateRecordedInspection1310(&base); err != nil {
		t.Fatalf("valid confirmed receipt: %v", err)
	}
	base.Chain.Reverted = true
	if err := validateRecordedInspection1310(&base); err == nil {
		t.Fatal("contradictory confirmed and reverted receipt accepted")
	}
	base.Chain.Confirmed = false
	if err := validateRecordedInspection1310(&base); err != nil {
		t.Fatalf("reverted receipt should remain diagnosable: %v", err)
	}
}
