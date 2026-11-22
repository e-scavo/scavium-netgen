package sqlite

import (
	"context"
	"math/big"
	"testing"
)

// A rejected idempotency conflict must roll back its transaction without
// damaging the committed original claim or preventing unrelated inserts.
func TestIter1648IdempotencyConflictRollbackPreservesOriginal(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	original := testClaim("iter1648-original")
	if _, err := s.CreateClaimWithIdempotency(ctx, original, "iter1648-key"); err != nil {
		t.Fatal(err)
	}
	conflict := testClaim("iter1648-conflict")
	conflict.AmountWei = new(big.Int).Add(original.AmountWei, big.NewInt(1))
	if _, err := s.CreateClaimWithIdempotency(ctx, conflict, "iter1648-key"); err == nil {
		t.Fatal("different payout reused idempotency key")
	}
	if _, err := s.GetClaim(ctx, conflict.ID); err == nil {
		t.Fatal("conflicting claim persisted")
	}
	got, err := s.GetClaimByIdempotencyKey(ctx, "iter1648-key")
	if err != nil || got.ID != original.ID || got.AmountWei.Cmp(original.AmountWei) != 0 {
		t.Fatalf("original changed: %+v, %v", got, err)
	}
	unrelated := testClaim("iter1648-unrelated")
	if _, err := s.CreateClaimWithIdempotency(ctx, unrelated, "iter1648-new-key"); err != nil {
		t.Fatalf("rollback left writer unusable: %v", err)
	}
}
