package worker

import (
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3143: the durable lease can be reconstructed from timestamps in
// different zones. Only absolute instants, never printed timezone offsets,
// determine authorization and duplicate-identity reconciliation.
func TestWorker3143ReservationClockTimezoneEquivalence(t *testing.T) {
	now := time.Date(2026, 11, 26, 14, 0, 0, 0, time.UTC)
	offset := time.FixedZone("UTC+02", 2*60*60)
	a := fakeClaim("clock-zones-3143")
	a.CreatedAt = now.Add(-2 * time.Hour)
	a.UpdatedAt = now.Add(-time.Hour)
	deadline := now
	a.NextAttemptAt = &deadline
	b := a
	b.CreatedAt = a.CreatedAt.In(offset)
	b.UpdatedAt = a.UpdatedAt.In(offset)
	otherDeadline := deadline.In(offset)
	b.NextAttemptAt = &otherDeadline
	if !validUnsentReservationAt3140(a, now) || !validUnsentReservationAt3140(b, now) {
		t.Fatal("equal durable instants in different zones must be eligible")
	}
	for _, batch := range [][]domain.Claim{{a, b}, {b, a}} {
		if _, exists := signedReservationIDsAt3141(batch, now)[a.ID]; exists {
			t.Fatal("timezone representation alone must not mark a duplicate lease contradictory")
		}
	}
	future := now.Add(time.Nanosecond)
	b.NextAttemptAt = &future
	for _, batch := range [][]domain.Claim{{a, b}, {b, a}} {
		if _, exists := signedReservationIDsAt3141(batch, now)[a.ID]; !exists {
			t.Fatal("different durable retry instants must protect the duplicate identity")
		}
	}
}
