package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter434: reopening the physical SQLite file must not erase uncertain payout
// evidence or make a subsequent worker preflight authorize a new reservation.
func TestConfirmedPreflight434PhysicalReopenRetainsUncertainEvidence(t *testing.T) {
	s, claimID := setupSendingRPC235(t)
	var seq int
	var dbPath string
	if err := s.db.QueryRowContext(context.Background(), `PRAGMA database_list`).Scan(&seq, new(string), &dbPath); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	cb := reopened.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{
		Client: rpc, MinConfirmations: 3, Owner: "physical-reopen-434", LeaseTTL: time.Second, MaxClaims: 1,
	})
	if err := cb(context.Background()); err == nil {
		t.Fatal("reopen accepted uncertain payout")
	}
	assertPendingWithoutProof320(t, reopened, claimID)
	if rpc.sends != 0 {
		t.Fatal("reopen triggered broadcast")
	}
}

// Iter434: two independent SQLite handles must observe the same held lease.
func TestConfirmedPreflight434IndependentHandlesHonorFence(t *testing.T) {
	s, claimID := setupSendingRPC235(t)
	defer s.Close()
	var seq int
	var dbPath string
	if err := s.db.QueryRowContext(context.Background(), `PRAGMA database_list`).Scan(&seq, new(string), &dbPath); err != nil {
		t.Fatal(err)
	}
	other, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	token, err := s.AcquireReconciliationFence(context.Background(), "first-handle-434", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	cb := other.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{
		Client: rpc, MinConfirmations: 3, Owner: "other-handle-434", LeaseTTL: time.Second, MaxClaims: 1,
	})
	if err := cb(context.Background()); err == nil {
		t.Fatal("second handle stole lease")
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
	if err := cb(context.Background()); err == nil {
		t.Fatal("unknown receipt accepted after lease release")
	}
	assertPendingWithoutProof320(t, other, claimID)
	if rpc.sends != 0 {
		t.Fatal("second handle broadcast")
	}
}

func TestConfirmedPreflight433NilStorePublicAPIs(t *testing.T) {
	var nilStore *Store
	if _, err := nilStore.ReconcileConfirmedSignedTransactionsRenewing348(context.Background(), nil, 3, "nil-433", time.Second, 1); err == nil || !strings.Contains(err.Error(), "requires sqlite store") {
		t.Fatalf("renewing nil store: %v", err)
	}
	if _, err := nilStore.ReconcileConfirmedSignedTransactionsFenced(context.Background(), nil, 3, ReconciliationFence{}, 1); err == nil || !strings.Contains(err.Error(), "requires sqlite store") {
		t.Fatalf("fenced nil store: %v", err)
	}
}
