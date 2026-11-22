package sqlite

import (
	"context"
	"errors"
	"testing"
)

// Regression: a cancelled request must not create a claim or consume its
// idempotency key, even when the write transaction cannot be started.
func TestIter1647CanceledIdempotentClaimDoesNotPersist(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := testClaim("iter1647-cancelled")
	_, err := s.CreateClaimWithIdempotency(ctx, c, "iter1647-key")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
	if _, err := s.GetClaim(context.Background(), c.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cancelled claim persisted: %v", err)
	}
	if _, err := s.GetClaimByIdempotencyKey(context.Background(), "iter1647-key"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cancelled idempotency key persisted: %v", err)
	}
	if _, err := s.CreateClaimWithIdempotency(context.Background(), c, "iter1647-key"); err != nil {
		t.Fatalf("cancelled key not reusable: %v", err)
	}
}
