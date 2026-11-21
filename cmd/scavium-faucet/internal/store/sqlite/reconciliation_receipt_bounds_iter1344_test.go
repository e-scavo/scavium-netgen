package sqlite

import (
	"github.com/ethereum/go-ethereum/common"
	"math"
	"testing"
	"time"
)

// Iter1344-1345: malformed RPC receipt metadata must not be accepted as
// diagnostic evidence, even when the receipt has not reached finality.
func TestReceiptEvidenceBounds1344_1345(t *testing.T) {
	base := &SendingRPCInspection{Evidence: SendingRecoveryEvidence{
		Classification: SendingUnresolvedJournal, SignedAttemptCount: 1,
		UnresolvedSignedAttemptCount: 1, UpdatedAt: time.Now().UTC(),
	}}
	base.Chain.ReceiptFound = true
	base.Chain.BlockHash = common.HexToHash("0x123")
	base.Chain.BlockNumber = 100
	base.Chain.ReceiptStatus = 1
	base.Chain.GasUsed = 21000
	if err := validateRecordedInspection1310(base); err != nil {
		t.Fatalf("valid immature receipt rejected: %v", err)
	}
	for _, tc := range []struct {
		name   string
		mutate func(*SendingRPCInspection)
	}{
		{"invalid-status", func(r *SendingRPCInspection) { r.Chain.ReceiptStatus = 2 }},
		{"gas-overflow", func(r *SendingRPCInspection) { r.Chain.GasUsed = math.MaxUint64 }},
		{"block-overflow", func(r *SendingRPCInspection) { r.Chain.BlockNumber = math.MaxUint64 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			altered := *base
			tc.mutate(&altered)
			if err := validateRecordedInspection1310(&altered); err == nil {
				t.Fatal("malformed RPC evidence accepted")
			}
		})
	}
}
