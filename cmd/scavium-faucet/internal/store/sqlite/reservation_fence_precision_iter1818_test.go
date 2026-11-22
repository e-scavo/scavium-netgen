package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter1818: a canonical expired fence must not be resurrected by SQLite's
// millisecond-rounded julianday predicate. A live fence must still reject
// payout reservation, and a successful reservation remains exclusive.
func TestReservation1818CanonicalFenceExpiryAndExclusivePayout(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("fence_expiry_1818")
	claim.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "operator-1818", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.DequeueOneForPayout(ctx); !errors.Is(err, domain.ErrReconciliationFenceActive) {
		t.Fatalf("live lease must block payout: %v", err)
	}
	// Preserve the durable generation and owner; only move the canonical
	// expiry into the past, simulating a crashed operator whose lease expired.
	expired := formatTime(time.Now().UTC().Add(-time.Second))
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1 AND generation=? AND owner=?`, expired, token.Generation, token.Owner); err != nil {
		t.Fatal(err)
	}
	reserved, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(reserved) != 1 || reserved[0].ID != claim.ID {
		t.Fatalf("expired lease must permit exactly one reservation: %+v, %v", reserved, err)
	}
	again, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(again) != 0 {
		t.Fatalf("second reservation must remain fenced by sending state: %+v, %v", again, err)
	}
}
