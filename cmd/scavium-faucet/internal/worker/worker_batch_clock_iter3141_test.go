package worker

import (
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3141: all entries in one malformed batch must be assessed against
// the same sampled clock. In particular, a deadline one nanosecond away must
// protect the durable ID throughout the entire cleanup decision.
func TestWorker3141MalformedBatchSingleClock(t *testing.T) {
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	future := now.Add(time.Nanosecond)
	bad := fakeClaim("batch-deadline-3141")
	bad.NextAttemptAt = &future
	safe := fakeClaim("independent-3141")
	for _, claims := range [][]domain.Claim{{bad, safe}, {safe, bad}} {
		protected := signedReservationIDsAt3141(claims, now)
		if _, ok := protected[bad.ID]; !ok {
			t.Fatal("future retry identity not protected")
		}
		if _, ok := protected[safe.ID]; ok {
			t.Fatal("independent valid reservation protected")
		}
		after := signedReservationIDsAt3141(claims, future)
		if _, ok := after[bad.ID]; ok {
			t.Fatal("expired retry incorrectly protected at boundary")
		}
	}
}
