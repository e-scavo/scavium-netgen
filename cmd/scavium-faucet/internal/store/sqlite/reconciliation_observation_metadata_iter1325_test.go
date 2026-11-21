package sqlite

import (
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

func TestObservationMetadata1325_1326(t *testing.T) {
	base := &SendingRPCInspection{Evidence: SendingRecoveryEvidence{
		Classification: SendingUnresolvedJournal, SignedAttemptCount: 1,
		UnresolvedSignedAttemptCount: 1, UpdatedAt: time.Now().UTC(),
	}}
	if err := validateRecordedInspection1310(base); err != nil {
		t.Fatalf("valid unmined: %v", err)
	}
	tests := []struct {
		name   string
		mutate func(*SendingRPCInspection)
	}{
		{"phantom block hash", func(r *SendingRPCInspection) { r.Chain.BlockHash = common.HexToHash("0x1") }},
		{"phantom block number", func(r *SendingRPCInspection) { r.Chain.BlockNumber = 10 }},
		{"phantom gas", func(r *SendingRPCInspection) { r.Chain.GasUsed = 21000 }},
		{"phantom status", func(r *SendingRPCInspection) { r.Chain.ReceiptStatus = 1 }},
		{"phantom fingerprint", func(r *SendingRPCInspection) { r.Chain.ReceiptEvidenceHash = common.HexToHash("0x1") }},
		{"receipt without block", func(r *SendingRPCInspection) { r.Chain.ReceiptFound = true }},
		{"receipt without number", func(r *SendingRPCInspection) {
			r.Chain.ReceiptFound = true
			r.Chain.BlockHash = common.HexToHash("0x1")
		}},
		{"receipt without hash", func(r *SendingRPCInspection) { r.Chain.ReceiptFound = true; r.Chain.BlockNumber = 10 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := *base
			tt.mutate(&r)
			if err := validateRecordedInspection1310(&r); err == nil {
				t.Fatal("invalid receipt metadata accepted")
			}
		})
	}
	valid := *base
	valid.Chain.ReceiptFound = true
	valid.Chain.BlockHash = common.HexToHash("0x1")
	valid.Chain.BlockNumber = 10
	if err := validateRecordedInspection1310(&valid); err != nil {
		t.Fatalf("valid immature receipt: %v", err)
	}
}
