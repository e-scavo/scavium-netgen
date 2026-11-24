package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter2169: the recovery pass must survive multiple successful heartbeat
// renewals. The original lease token expires during this RPC; all subsequent
// fence checks and the final release must use the refreshed token.
func TestRenewingBatch2169SurvivesMultipleTokenExpirations(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	rpc := &slowReceiptRPC352{
		reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound},
		delay:               1600 * time.Millisecond,
	}
	result, err := s.ReconcileConfirmedSignedTransactionsRenewing348(context.Background(), rpc, 3, "refresh-2169", 600*time.Millisecond, 1)
	if err != nil {
		t.Fatalf("renewing pass failed after original token expiry: %v", err)
	}
	if result.Inspected != 1 || result.Unresolved != 1 || result.Resolved != 0 {
		t.Fatalf("unexpected result: %+v", result)
	}
	assertPendingWithoutProof320(t, s, id)
	next, err := s.AcquireReconciliationFence(context.Background(), "after-refresh-2169", time.Second)
	if err != nil {
		t.Fatalf("renewed lease not released: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *next); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
