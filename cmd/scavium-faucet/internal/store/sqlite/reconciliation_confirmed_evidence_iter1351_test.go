package sqlite

import (
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// The shared observation validator is a public-facing diagnostic boundary:
// malformed final receipts must be rejected before persistence or resolution.
func TestConfirmedEvidenceBoundary1351And1352(t *testing.T) {
	baseline := &SendingRPCInspection{Evidence: SendingRecoveryEvidence{Classification: SendingUnresolvedJournal, SignedAttemptCount: 1, UnresolvedSignedAttemptCount: 1, UpdatedAt: time.Now().UTC()}}
	baseline.Chain.ReceiptFound = true
	baseline.Chain.Confirmed = true
	baseline.Chain.Reverted = false
	baseline.Chain.Confirmations = 3
	baseline.Chain.ReceiptStatus = 1
	baseline.Chain.GasUsed = 21000
	baseline.Chain.ReceiptEvidenceHash = common.HexToHash("0x1234")
	baseline.Chain.BlockHash = common.HexToHash("0x5678")
	baseline.Chain.BlockNumber = 100
	if err := validateRecordedInspection1310(baseline); err != nil {
		t.Fatalf("valid confirmed receipt: %v", err)
	}
	cases := []struct {
		name, want string
		mutate     func(*SendingRPCInspection)
	}{
		{"missing fingerprint", "fingerprint", func(r *SendingRPCInspection) { r.Chain.ReceiptEvidenceHash = common.Hash{} }},
		{"missing gas", "gas", func(r *SendingRPCInspection) { r.Chain.GasUsed = 0 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			copy := *baseline
			tc.mutate(&copy)
			if err := validateRecordedInspection1310(&copy); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error=%v", err)
			}
		})
	}
}
