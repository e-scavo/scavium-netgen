package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

func TestRenewingBatch349UnminedReleases(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	result, err := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "renewing-349", time.Second, 1)
	if err != nil || result.Inspected != 1 || result.Unresolved != 1 || result.Resolved != 0 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	next, err := s.AcquireReconciliationFence(ctx, "after-349", time.Second)
	if err != nil {
		t.Fatalf("lease was not released: %v", err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *next); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}

func TestRenewingBatch350RejectsInvalidAndHeldLease(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	rpc := &reconciliationRPC86{chainID: 31337, receiptErr: ethereum.NotFound}
	for _, ttl := range []time.Duration{0, time.Millisecond, 299 * time.Millisecond, time.Hour + time.Second} {
		result, err := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "invalid-350", ttl, 1)
		if err == nil || result.Inspected != 0 {
			t.Fatalf("ttl=%s result=%+v err=%v", ttl, result, err)
		}
	}
	token, err := s.AcquireReconciliationFence(ctx, "held-350", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	result, err := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "other-350", time.Second, 1)
	if err == nil || result.Inspected != 0 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}

func TestRenewingBatch351CancelledBeforeAcquire(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rpc := &reconciliationRPC86{chainID: 31337, receiptErr: ethereum.NotFound}
	result, err := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "cancel-351", time.Second, 1)
	if err == nil || result.Inspected != 0 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	next, err := s.AcquireReconciliationFence(context.Background(), "after-cancel-351", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *next); err != nil {
		t.Fatal(err)
	}
}
