package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2182: even a valid replacement lease must not silently transfer an
// already-running recovery batch to a different fencing generation.
func TestFencedBatch2182RejectsProviderGenerationSwitch(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "pin-2182", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	calls := 0
	provider := func() ReconciliationFence {
		calls++
		value := *fence
		if calls >= 2 {
			value.Generation++
		}
		return value
	}
	if _, err := s.reconcileConfirmedSignedTransactionsWithToken2169(ctx, rpc, 3, provider, 10); err == nil {
		t.Fatal("recovery accepted switched authority generation")
	}
	if calls < 2 {
		t.Fatalf("expected repeated token consultation, got %d", calls)
	}
	if rpc.sends != 0 {
		t.Fatal("recovery broadcasted payout")
	}
	assertPendingWithoutProof320(t, s, id)
}

// Iter2183: changing only the owner must also invalidate a running batch;
// the generation alone is not a sufficient identity boundary.
func TestFencedBatch2183RejectsProviderOwnerSwitch(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "pin-owner-2183", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: &types.Header{Number: big.NewInt(100)}}
	calls := 0
	provider := func() ReconciliationFence {
		calls++
		value := *fence
		if calls >= 2 {
			value.Owner = "other-owner-2183"
		}
		return value
	}
	_, err = s.reconcileConfirmedSignedTransactionsWithToken2169(ctx, rpc, 3, provider, 10)
	if err == nil || !strings.Contains(err.Error(), "fence") {
		t.Fatalf("expected fenced rejection, got %v", err)
	}
	if calls < 2 {
		t.Fatalf("expected multiple token reads, got %d", calls)
	}
	assertPendingWithoutProof320(t, s, id)
}
