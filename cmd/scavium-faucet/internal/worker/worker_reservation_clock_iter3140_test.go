package worker

import (
	"testing"
	"time"
)

// Impl26/3140: validate every timestamp using the same sampled instant,
// including the exact retry boundary, instead of independently sampling the
// clock for each field. This test is deterministic and does not sleep.
func TestWorker3140ReservationSingleClockBoundary(t *testing.T) {
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	claim := fakeClaim("single-clock-3140")
	created := now.Add(-time.Hour)
	updated := now
	retry := now.Add(time.Nanosecond)
	claim.CreatedAt = created
	claim.UpdatedAt = updated
	claim.NextAttemptAt = &retry
	if validUnsentReservationAt3140(claim, now) {
		t.Fatal("future retry authorized at sampled instant")
	}
	if !validUnsentReservationAt3140(claim, retry) {
		t.Fatal("retry deadline must be eligible at its exact instant")
	}
	claim.UpdatedAt = now.Add(time.Nanosecond)
	if validUnsentReservationAt3140(claim, now) {
		t.Fatal("future revision authorized at sampled instant")
	}
	claim.UpdatedAt = now
	claim.CreatedAt = now.Add(time.Nanosecond)
	if validUnsentReservationAt3140(claim, now) {
		t.Fatal("future creation authorized at sampled instant")
	}
	claim.CreatedAt = created
	claim.NextAttemptAt = nil
	if !validUnsentReservationAt3140(claim, now) {
		t.Fatal("valid legacy claim rejected")
	}
}
