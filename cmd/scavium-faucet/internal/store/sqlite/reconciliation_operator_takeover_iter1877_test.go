package sqlite

import (
	"context"
	"testing"
	"time"
)

// Iter1877-1878: the public operator must not steal a still-live lease, and
// after explicit release a successor must resolve the original signed payout
// exactly once without broadcasting or changing its durable journal identity.
func TestIter1877PublicOperatorLiveOwnerThenSuccessor(t *testing.T) {
	s, claim, rpc := recoveryFixture817(t)
	defer s.Close()
	ctx := context.Background()
	owner, err := s.AcquireReconciliationFence(ctx, "active-1877", 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	result, err := s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "blocked-1877", 10*time.Second, 1)
	if err == nil {
		t.Fatalf("second operator acquired live lease: %+v", result)
	}
	assertPendingWithoutProof320(t, s, claim)
	if rpc.sends != 0 {
		t.Fatal("blocked operator broadcast")
	}
	if err := s.ReleaseReconciliationFence(ctx, *owner); err != nil {
		t.Fatal(err)
	}
	result, err = s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "successor-1878", 10*time.Second, 1)
	if err != nil {
		t.Fatal(err)
	}
	if result.Resolved != 1 {
		t.Fatalf("successor did not resolve: %+v", result)
	}
	assertSingleConfirmation1076(t, s, claim)
	result, err = s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "repeat-1878", 10*time.Second, 1)
	if err != nil || result.Resolved != 0 {
		t.Fatalf("repeat confirmed twice: %+v, %v", result, err)
	}
	assertSingleConfirmation1076(t, s, claim)
	if rpc.sends != 0 {
		t.Fatal("successor rebroadcast")
	}
}
