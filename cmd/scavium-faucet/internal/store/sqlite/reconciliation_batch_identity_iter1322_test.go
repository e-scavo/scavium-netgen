package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

func TestBatchObservationMustMatchSignedSnapshot1322_1323(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	attempts, err := s.listUnresolvedSignedAttemptsLimited323(ctx, 2)
	if err != nil || len(attempts) != 1 {
		t.Fatalf("attempts=%d err=%v", len(attempts), err)
	}
	a := attempts[0]
	report := &SendingRPCInspection{ClaimID: claim, Evidence: SendingRecoveryEvidence{
		ClaimID: claim, Classification: SendingUnresolvedJournal, SignedAttemptCount: 1,
		UnresolvedSignedAttemptCount: 1, UpdatedAt: time.Now().UTC(),
		UnresolvedAttempt: &UnresolvedPayoutReference{TxHash: a.Hash.Hex(), SenderAddress: a.Sender.Hex(), Nonce: int64(a.Nonce), ChainID: a.ChainID, PreparedAt: a.PreparedAt},
	}}
	report.Chain.Hash = a.Hash
	if err := validateBatchObservation1322(report, a); err != nil {
		t.Fatalf("valid unresolved evidence rejected: %v", err)
	}
	cases := []struct {
		name   string
		mutate func(*SendingRPCInspection)
	}{
		{"wrong claim", func(r *SendingRPCInspection) { r.Evidence.ClaimID = "wrong" }},
		{"wrong hash", func(r *SendingRPCInspection) { r.Chain.Hash = common.HexToHash("0xdead") }},
		{"wrong reference", func(r *SendingRPCInspection) { r.Evidence.UnresolvedAttempt.TxHash = "0xbeef" }},
		{"wrong sender", func(r *SendingRPCInspection) { r.Evidence.UnresolvedAttempt.SenderAddress = "0x123" }},
		{"wrong nonce", func(r *SendingRPCInspection) { r.Evidence.UnresolvedAttempt.Nonce++ }},
		{"wrong network", func(r *SendingRPCInspection) { r.Evidence.UnresolvedAttempt.ChainID++ }},
		{"mismatched timestamp", func(r *SendingRPCInspection) { r.Evidence.UnresolvedAttempt.PreparedAt = a.PreparedAt.Add(time.Second) }},
		{"missing timestamp", func(r *SendingRPCInspection) { r.Evidence.UnresolvedAttempt.PreparedAt = time.Time{} }},
		{"missing reference", func(r *SendingRPCInspection) { r.Evidence.UnresolvedAttempt = nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clone := *report
			ref := *report.Evidence.UnresolvedAttempt
			clone.Evidence.UnresolvedAttempt = &ref
			tc.mutate(&clone)
			if err := validateBatchObservation1322(&clone, a); err == nil {
				t.Fatal("detached observation accepted")
			}
		})
	}
}
