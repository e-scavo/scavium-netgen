package worker

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Iter432: the preflight is a per-batch gate, not a one-time startup check.
// A previously healthy callback cannot authorize a later failed batch.
func TestWorker432RecoveryRecheckedEveryBatch(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("first-432")}}}
	sender := &hashSender495{}
	calls := 0
	guardFailure := errors.New("recovery lease lost on next batch")
	cfg := DefaultConfig()
	cfg.BatchSize = 1
	w := New(q, sender, cfg, nil).WithConfirmedRecovery422(func(context.Context) error {
		calls++
		if calls == 2 {
			return guardFailure
		}
		return nil
	})
	if err := w.processBatch(context.Background()); err != nil {
		t.Fatalf("first batch: %v", err)
	}
	beforeSends := sender.calls
	beforeReservations := q.attempts
	q.claims = []domain.Claim{fakeClaim("second-432")}
	if err := w.processBatch(context.Background()); !errors.Is(err, guardFailure) {
		t.Fatalf("second batch: %v", err)
	}
	if calls != 2 || sender.calls != beforeSends || q.attempts != beforeReservations || len(q.claims) != 1 {
		t.Fatalf("failed guard allowed second payout: calls=%d sends=%d reservations=%d claims=%d", calls, sender.calls, q.attempts, len(q.claims))
	}
}
