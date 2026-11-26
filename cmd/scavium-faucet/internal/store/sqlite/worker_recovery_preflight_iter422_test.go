package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

func TestWorkerPreflight422UnresolvedFailsClosed(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	callback := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{
		Client: rpc, MinConfirmations: 3, Owner: "worker-422-unresolved", LeaseTTL: time.Second, MaxClaims: 1,
	})
	if err := callback(context.Background()); err == nil || !strings.Contains(err.Error(), "requires manual review") {
		t.Fatalf("expected fail-closed unresolved preflight, got %v", err)
	}
	assertPendingWithoutProof320(t, s, id)
	if rpc.sends != 0 {
		t.Fatal("preflight broadcasted a transaction")
	}
}

func TestWorkerPreflight422InvalidConfigFailsClosed(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	callback := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{})
	if err := callback(context.Background()); err == nil {
		t.Fatal("invalid configuration accepted")
	}
}

func TestWorkerPreflight422HeldLeaseFailsClosed(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	token, err := s.AcquireReconciliationFence(context.Background(), "held-422", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer s.ReleaseReconciliationFence(context.Background(), *token)
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	callback := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "worker-422-other", LeaseTTL: time.Second, MaxClaims: 1})
	if err := callback(context.Background()); err == nil {
		t.Fatal("held lease accepted")
	}
	assertPendingWithoutProof320(t, s, id)
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}

func TestWorkerPreflight422CancellationFailsClosed(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	callback := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "worker-422-cancel", LeaseTTL: time.Second, MaxClaims: 1})
	if err := callback(ctx); err == nil {
		t.Fatal("cancelled preflight accepted")
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}

func TestWorkerPreflight422EmptyInventoryAllowsProgress(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	callback := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{
		Client: rpc, MinConfirmations: 3, Owner: "worker-422-empty", LeaseTTL: time.Second, MaxClaims: 1,
	})
	if err := callback(context.Background()); err != nil {
		t.Fatalf("empty inventory should pass: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("preflight must never broadcast")
	}
}

// A sending reservation without a signed journal is not evidence of an
// unsent transaction. It must block the opt-in preflight even with zero
// unresolved journal entries and an otherwise healthy RPC.
func TestWorkerPreflight422SendingWithoutJournalFailsClosed(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if _, err := s.db.ExecContext(context.Background(), `DELETE FROM signed_transaction_attempts WHERE claim_id=?`, id); err == nil {
		t.Fatal("immutable signed journal unexpectedly deleted")
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	callback := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{
		Client: rpc, MinConfirmations: 3, Owner: "worker-422-no-journal", LeaseTTL: time.Second, MaxClaims: 1,
	})
	if err := callback(context.Background()); err == nil || !strings.Contains(err.Error(), "manual review") {
		t.Fatalf("sending without journal accepted: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("preflight broadcasted")
	}
}

// A journal marked resolved while its claim is still sending must not
// authorize a second payout. The inventory must remain fail-closed.
func TestWorkerPreflight422ResolvedHistoryStillSendingFailsClosed(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if _, err := s.db.ExecContext(context.Background(), `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	callback := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{
		Client: rpc, MinConfirmations: 3, Owner: "worker-422-resolved-sending", LeaseTTL: time.Second, MaxClaims: 1,
	})
	if err := callback(context.Background()); err == nil {
		t.Fatal("resolved journal with sending claim accepted")
	}
	if rpc.sends != 0 {
		t.Fatal("preflight broadcasted")
	}
}
