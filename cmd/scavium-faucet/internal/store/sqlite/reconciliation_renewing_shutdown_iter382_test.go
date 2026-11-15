package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter382: cancellation while a receipt RPC is running must leave the signed
// transfer unresolved and allow another operator to acquire the released lease.
func TestRenewingShutdown382CancellationAndLeaseRelease(t *testing.T) {
	for i := 0; i < 3; i++ {
		s, id := setupSendingRPC235(t)
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
		rpc := &slowReceiptRPC352{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}, delay: time.Second}
		_, err := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "shutdown-382", 600*time.Millisecond, 1)
		cancel()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("iteration %d: %v", i, err)
		}
		assertPendingWithoutProof320(t, s, id)
		token, e := s.AcquireReconciliationFence(context.Background(), "next-382", time.Second)
		if e != nil {
			t.Fatalf("iteration %d: fence not released: %v", i, e)
		}
		if e = s.ReleaseReconciliationFence(context.Background(), *token); e != nil {
			t.Fatal(e)
		}
		if rpc.sends != 0 {
			t.Fatal("unexpected broadcast")
		}
		s.Close()
	}
}

// Iter383: the renewing operator must not steal an already held lease or
// broadcast while a different reconciliation operator owns the database.
func TestRenewingShutdown383PreservesOtherOperatorLease(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	held, err := s.AcquireReconciliationFence(ctx, "first-383", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, receiptErr: ethereum.NotFound}
	_, err = s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "second-383", time.Second, 1)
	if err == nil {
		t.Fatal("second operator acquired live lease")
	}
	if e := s.validateReconciliationFenceRead321(ctx, *held); e != nil {
		t.Fatalf("original lease lost: %v", e)
	}
	assertPendingWithoutProof320(t, s, id)
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
	if err = s.ReleaseReconciliationFence(ctx, *held); err != nil {
		t.Fatal(err)
	}
}
