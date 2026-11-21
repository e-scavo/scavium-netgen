package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter1329: a caller cannot erase the immutable preparation time from a
// previously read signed journal and still pass the recovery preflight.
func TestBatchPreflightRejectsZeroPreparation1329(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	attempts, err := s.listUnresolvedSignedAttemptsLimited323(ctx, 2)
	if err != nil || len(attempts) != 1 {
		t.Fatalf("attempts=%d err=%v", len(attempts), err)
	}
	attempts[0].PreparedAt = time.Time{}
	if err := s.validateExclusiveRecoverySnapshot336(ctx, attempts); err == nil {
		t.Fatal("zero preparation snapshot accepted")
	}
}

// Iter1330: an unresolved batch must preserve its exact journal identity and
// finish with the same sending reservation, without rebroadcasting.
func TestBatchFinalSnapshotUnresolved1330(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "batch-final-1330", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err != nil || result.Inspected != 1 || result.Resolved != 0 || result.Unresolved != 1 || rpc.sends != 0 {
		t.Fatalf("result=%+v err=%v sends=%d", result, err, rpc.sends)
	}
	attempts, err := s.listUnresolvedSignedAttemptsLimited323(ctx, 2)
	if err != nil || len(attempts) != 1 || attempts[0].ClaimID != claim {
		t.Fatalf("journal=%+v err=%v", attempts, err)
	}
}
