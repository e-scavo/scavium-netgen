package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// The read-only inventory must detect a queued payout with signed history
// before reconciliation can record new observations or contact RPC.
func TestConfirmedPreflight426QueuedSignedHistoryRejected(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if _, err := s.db.ExecContext(context.Background(), `UPDATE requests SET status='queued' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "queued-history-426", LeaseTTL: time.Second, MaxClaims: 1})
	err := cb(context.Background())
	if err == nil || !strings.Contains(err.Error(), "unresolved signed journal outside sending reservation") {
		t.Fatalf("expected queued replay guard, got %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("preflight broadcasted")
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "after-queued-426", time.Second)
	if err != nil {
		t.Fatalf("lease not released: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}

// The opt-in preflight must reject cancellation without acquiring a fence or
// issuing RPC calls; cancellation is not evidence of an unsent payout.
func TestConfirmedPreflight426CancelledContextDoesNotAcquireFence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "cancel-before-426", LeaseTTL: time.Second, MaxClaims: 1})
	if err := cb(ctx); err == nil {
		t.Fatal("cancelled preflight succeeded")
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "after-cancel-426", time.Second)
	if err != nil {
		t.Fatalf("cancelled callback left lease: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
