package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter1428: a one-shot operator cannot renew its lease. A responsive RPC
// provider may return an unresolved receipt after the lease has expired;
// this must never be reported as a successful recovery. The next owner must
// be able to acquire the lease without a broadcast or a confirmed mutation.
func TestRecoveryPostflight1428OneShotExpiredLeaseFailsClosed(t *testing.T) {
	s, claimID := setupSendingRPC235(t)
	defer s.Close()
	rpc := &slowReceiptRPC352{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}, delay: 300 * time.Millisecond}
	_, err := s.ReconcileConfirmedSignedTransactionsOnce345(context.Background(), rpc, 3, "expired-1428", 120*time.Millisecond, 1)
	if err == nil || !strings.Contains(err.Error(), "lease") {
		t.Fatalf("one-shot recovery acknowledged expired lease: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
	assertPendingWithoutProof320(t, s, claimID)
	token, err := s.AcquireReconciliationFence(context.Background(), "after-expired-1428", time.Second)
	if err != nil {
		t.Fatalf("successor lease unavailable: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}

// Iter1428: unlike the one-shot operator, the renewing operator must keep
// the same lease alive through RPC and postflight, then release it exactly
// once. This contrast protects both operator modes against regressions.
func TestRecoveryPostflight1428RenewingSurvivesSlowRPC(t *testing.T) {
	s, claimID := setupSendingRPC235(t)
	defer s.Close()
	rpc := &slowReceiptRPC352{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}, delay: 400 * time.Millisecond}
	summary, err := s.ReconcileConfirmedSignedTransactionsRenewing348(context.Background(), rpc, 3, "renew-1428", 600*time.Millisecond, 1)
	if err != nil {
		t.Fatalf("renewing operator lost lease: %v", err)
	}
	if summary.Inspected != 1 || summary.Unresolved != 1 || summary.Resolved != 0 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
	assertPendingWithoutProof320(t, s, claimID)
	token, err := s.AcquireReconciliationFence(context.Background(), "after-renew-1428", time.Second)
	if err != nil {
		t.Fatalf("successor lease unavailable: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}
