package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"testing"
	"time"
)

// Iter431: the guard must not steal another process' reconciliation fence.
// A second invocation succeeds only after the first owner explicitly releases.
func TestConfirmedPreflight431ForeignLeaseNeverStolen(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	first, err := s.AcquireReconciliationFence(context.Background(), "foreign-431", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "contender-431", LeaseTTL: time.Second, MaxClaims: 1})
	for i := 0; i < 2; i++ {
		if err := cb(context.Background()); err == nil {
			t.Fatal("foreign lease bypassed")
		}
	}
	assertPendingWithoutProof320(t, s, id)
	if err := s.ReleaseReconciliationFence(context.Background(), *first); err != nil {
		t.Fatal(err)
	}
	if err := cb(context.Background()); err == nil {
		t.Fatal("unresolved payout unexpectedly accepted after lease release")
	}
	assertPendingWithoutProof320(t, s, id)
	if rpc.sends != 0 {
		t.Fatal("preflight broadcast a payout")
	}
}
