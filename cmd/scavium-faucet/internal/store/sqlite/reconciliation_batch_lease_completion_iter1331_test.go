package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A lease revoked by a competing operator while the RPC is outstanding must
// never yield a successful batch, even when the transaction is still unmined.
type leaseRevokingRPC1331 struct {
	*reconciliationRPC86
	revoke func() error
}

func (c *leaseRevokingRPC1331) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	if c.revoke != nil {
		f := c.revoke
		c.revoke = nil
		if err := f(); err != nil {
			return nil, err
		}
	}
	return c.reconciliationRPC86.TransactionReceipt(ctx, hash)
}

func TestFencedBatchRevokedDuringUnminedRPC1331(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "revoked-1331", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &leaseRevokingRPC1331{
		reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound},
		revoke:              func() error { return s.ReleaseReconciliationFence(ctx, *token) },
	}
	result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *token, 1)
	if err == nil {
		t.Fatalf("revoked lease accepted: %+v", result)
	}
	// Iter1333: errors after inspecting an unresolved claim must retain
	// the unresolved count for reliable operator accounting.
	if result.Inspected != 1 || result.Resolved != 0 || result.Unresolved != 1 {
		t.Fatalf("invalid partial batch accounting: %+v", result)
	}
	if rpc.sends != 0 {
		t.Fatalf("unexpected broadcast: %d", rpc.sends)
	}
}
