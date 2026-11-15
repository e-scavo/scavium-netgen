package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestReservation371ClassifiesOnlyHealthyLiveLeaseAsDeferred(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "classification-371", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.DequeueOneForPayout(ctx); !errors.Is(err, domain.ErrReconciliationFenceActive) {
		t.Fatalf("expected deferrable contention: %v", err)
	}
	if _, err := s.DequeueBatch(ctx, 1); !errors.Is(err, domain.ErrReconciliationFenceActive) {
		t.Fatalf("legacy queue must defer: %v", err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at='corrupt' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DequeueOneForPayout(ctx); err == nil || errors.Is(err, domain.ErrReconciliationFenceActive) {
		t.Fatalf("corrupt fence must be fatal, not deferred: %v", err)
	}
	if _, err := s.DequeueBatch(ctx, 1); err == nil || errors.Is(err, domain.ErrReconciliationFenceActive) {
		t.Fatalf("corrupt legacy fence must be fatal: %v", err)
	}
}
