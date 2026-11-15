package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// slowReceiptRPC352 simulates a responsive but slow RPC provider: the lease
// must be renewed while the single receipt query is still in flight.
type slowReceiptRPC352 struct {
	*reconciliationRPC86
	delay time.Duration
}

func (c *slowReceiptRPC352) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	select {
	case <-time.After(c.delay):
		return nil, ethereum.NotFound
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestRenewingBatch352SurvivesSlowReceipt(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	rpc := &slowReceiptRPC352{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}, delay: 800 * time.Millisecond}
	result, err := s.ReconcileConfirmedSignedTransactionsRenewing348(context.Background(), rpc, 3, "slow-352", 450*time.Millisecond, 1)
	if err != nil {
		t.Fatalf("renewing recovery failed: %v", err)
	}
	if result.Inspected != 1 || result.Unresolved != 1 || result.Resolved != 0 {
		t.Fatalf("unexpected result: %+v", result)
	}
	assertPendingWithoutProof320(t, s, id)
	next, err := s.AcquireReconciliationFence(context.Background(), "after-slow-352", time.Second)
	if err != nil {
		t.Fatalf("lease not released: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *next); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}

func TestRenewingBatch353CancelsBlockedReceiptAndReleases(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	rpc := &slowReceiptRPC352{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}, delay: time.Second}
	result, err := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "cancel-353", 600*time.Millisecond, 1)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline, got result=%+v err=%v", result, err)
	}
	assertPendingWithoutProof320(t, s, id)
	next, e := s.AcquireReconciliationFence(context.Background(), "after-cancel-353", time.Second)
	if e != nil {
		t.Fatalf("lease not released: %v", e)
	}
	if e = s.ReleaseReconciliationFence(context.Background(), *next); e != nil {
		t.Fatal(e)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
