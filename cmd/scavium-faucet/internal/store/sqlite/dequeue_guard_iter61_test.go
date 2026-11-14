package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A concurrent state change (or a rejected transition) must never return a
// claim to a sender unless SQLite actually reserved that claim.
func TestDequeueRequiresSuccessfulReservationIter61(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("dequeue_guard_61")
	claim.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	// Simulate a transition that cannot be reserved after it was selected.
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER deny_dequeue_61 BEFORE UPDATE OF status ON requests WHEN OLD.id = 'dequeue_guard_61' AND NEW.status = 'sending' BEGIN SELECT RAISE(IGNORE); END`); err != nil {
		t.Fatal(err)
	}
	batch, err := s.DequeueBatch(ctx, 1)
	if err == nil {
		t.Fatalf("dequeue returned %d claims despite a skipped reservation", len(batch))
	}
	if len(batch) != 0 {
		t.Fatalf("unreserved claims returned: %d", len(batch))
	}
	got, err := s.GetClaim(ctx, claim.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.ClaimStatusQueued {
		t.Fatalf("status = %s, want queued", got.Status)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER deny_dequeue_61`); err != nil {
		t.Fatal(err)
	}
	batch, err = s.DequeueBatch(ctx, 1)
	if err != nil || len(batch) != 1 || batch[0].ID != claim.ID {
		t.Fatalf("recovered dequeue: %v, %#v", err, batch)
	}
}
