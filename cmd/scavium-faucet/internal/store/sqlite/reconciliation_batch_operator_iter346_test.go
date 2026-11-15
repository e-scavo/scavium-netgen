package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"testing"
	"time"
)

func TestOneShotFencedReconciliation346UnminedAndReleases(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	summary, err := s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "one-shot-346", time.Minute, 1)
	if err != nil || summary.Inspected != 1 || summary.Resolved != 0 || summary.Unresolved != 1 {
		t.Fatalf("summary=%+v err=%v", summary, err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status=%s err=%v", status, err)
	}
	next, err := s.AcquireReconciliationFence(ctx, "second-346", time.Minute)
	if err != nil {
		t.Fatalf("lease not released: %v", err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *next); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatal("broadcast attempted")
	}
}

func TestOneShotFencedReconciliation346RejectsHeldLease(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "held-346", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer s.ReleaseReconciliationFence(ctx, *token)
	rpc := &reconciliationRPC86{chainID: 31337, receiptErr: ethereum.NotFound}
	summary, err := s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "other-346", time.Minute, 1)
	if err == nil || summary.Inspected != 0 || rpc.sends != 0 {
		t.Fatalf("summary=%+v err=%v sends=%d", summary, err, rpc.sends)
	}
}

func TestOneShotFencedReconciliation346RejectsInvalidBeforeLease(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	rpc := &reconciliationRPC86{chainID: 31337, receiptErr: ethereum.NotFound}
	summary, err := s.ReconcileConfirmedSignedTransactionsOnce345(context.Background(), rpc, 0, "bad-346", time.Minute, 1)
	if err == nil || summary.Inspected != 0 {
		t.Fatalf("summary=%+v err=%v", summary, err)
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "after-invalid-346", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}

func TestOneShotFencedReconciliation347CancelledBeforeAcquire(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rpc := &reconciliationRPC86{chainID: 31337, receiptErr: ethereum.NotFound}
	summary, err := s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "cancel-347", time.Minute, 1)
	if err == nil || summary.Inspected != 0 || rpc.sends != 0 {
		t.Fatalf("summary=%+v err=%v", summary, err)
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "after-cancel-347", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}
