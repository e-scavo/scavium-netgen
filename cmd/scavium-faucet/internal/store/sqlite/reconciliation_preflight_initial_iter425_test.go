package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// An unknown broadcast with no journal cannot be repaired by a receipt
// reconciler. Reject it before any RPC observations are written.
func TestConfirmedPreflight425NoJournalRejectedBeforeReconcile(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if _, err := s.db.ExecContext(context.Background(), `DELETE FROM signed_transaction_attempts WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "preflight-nojournal-425", LeaseTTL: time.Second, MaxClaims: 1})
	err := cb(context.Background())
	if err == nil || !strings.Contains(err.Error(), "initial sending reservation") {
		t.Fatalf("expected early manual review: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "after-nojournal-425", time.Second)
	if err != nil {
		t.Fatalf("lease not released: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}

func TestConfirmedPreflight425ResolvedJournalRejectedBeforeReconcile(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if _, err := s.db.ExecContext(context.Background(), `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "preflight-resolved-425", LeaseTTL: time.Second, MaxClaims: 1})
	err := cb(context.Background())
	if err == nil || !strings.Contains(err.Error(), "initial sending reservation") {
		t.Fatalf("expected early manual review: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
