package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter365/2414: a caller-owned lease can expire during an unresolved RPC lookup.
// The batch must not return a clean success after losing that authority.
// Iter2414: SQLite may reject the expired writer reservation before the later
// completion check. That earlier failure is equally fail-closed: the test
// must accept either rejection boundary, never a successful batch.
func TestFencedBatch365RejectsExpiredLeaseAtCompletion(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	token, err := s.AcquireReconciliationFence(context.Background(), "completion-365", 350*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &slowReceiptRPC352{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}, delay: 650 * time.Millisecond}
	result, err := s.ReconcileConfirmedSignedTransactionsFenced(context.Background(), rpc, 3, *token, 1)
	if err == nil || !(strings.Contains(err.Error(), "lease lost at completion") || strings.Contains(err.Error(), "reconciliation fence expired during RPC") || strings.Contains(err.Error(), "reconciliation writer lost its fence")) {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	if result.Inspected != 1 || result.Resolved != 0 || result.Unresolved != 1 {
		t.Fatalf("expired authority must report inspected claim as unresolved: %+v", result)
	}
	assertPendingWithoutProof320(t, s, id)
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}

// Iter366: a renewing operator retains authority across the same slow RPC.
func TestRenewingBatch366MaintainsLeaseThroughCompletion(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	// The race detector and a busy CI host can delay SQLite writes by hundreds
	// of milliseconds. A 450ms lease with a 225ms renewal timeout turns this
	// into a scheduler/SQLite contention test instead of a renewal test.
	// Keep the RPC slower than the lease, so at least one heartbeat is still
	// necessary, but give the renewal transaction a realistic time budget.
	rpc := &slowReceiptRPC352{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}, delay: 4 * time.Second}
	result, err := s.ReconcileConfirmedSignedTransactionsRenewing348(context.Background(), rpc, 3, "completion-366", 3*time.Second, 1)
	if err != nil || result.Inspected != 1 || result.Unresolved != 1 || result.Resolved != 0 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	assertPendingWithoutProof320(t, s, id)
	// Iter3759: successful completion must release the renewing fence.
	// A subsequent operator must be able to acquire immediately, rather than
	// waiting for the former owner's TTL to expire.
	next, acquireErr := s.AcquireReconciliationFence(context.Background(), "completion-3759-next", time.Second)
	if acquireErr != nil {
		t.Fatalf("renewing completion retained its lease: %v", acquireErr)
	}
	if releaseErr := s.ReleaseReconciliationFence(context.Background(), *next); releaseErr != nil {
		t.Fatal(releaseErr)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
