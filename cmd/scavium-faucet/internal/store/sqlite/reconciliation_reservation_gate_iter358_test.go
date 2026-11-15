package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestReservationBlockedByOperatorFence358(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "operator-358", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for _, reserve := range []struct {
		name string
		call func() error
	}{
		{"exclusive", func() error { _, err := s.DequeueOneForPayout(ctx); return err }},
		{"legacy", func() error { _, err := s.DequeueBatch(ctx, 1); return err }},
	} {
		t.Run(reserve.name, func(t *testing.T) {
			err := reserve.call()
			if err == nil || !strings.Contains(err.Error(), "reconciliation fence") {
				t.Fatalf("expected fence rejection: %v", err)
			}
		})
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
}

func TestReservationRejectsCorruptOperatorFence359(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at='corrupt' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	for _, reserve := range []func() error{
		func() error { _, err := s.DequeueOneForPayout(ctx); return err },
		func() error { _, err := s.DequeueBatch(ctx, 1); return err },
	} {
		if err := reserve(); err == nil {
			t.Fatal("corrupt fence permitted payout reservation")
		}
	}
}
