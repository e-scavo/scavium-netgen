package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter1875: an EVM receipt with status=failed is canonical evidence of a
// reverted execution, not evidence that the payout succeeded. Preserve the
// signed journal and reservation until a human resolves the failed transfer.
func TestIter1875OneShotRevertedReceiptCannotConfirm(t *testing.T) {
	s, claim, rpc := recoveryFixture817(t)
	defer s.Close()
	rpc.receipt.Status = types.ReceiptStatusFailed
	ctx := context.Background()
	result, err := s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "reverted-1875", 10*time.Second, 1)
	if err == nil && result.Resolved != 0 {
		t.Fatalf("reverted payout confirmed: %+v", result)
	}
	assertPendingWithoutProof320(t, s, claim)
	if rpc.sends != 0 {
		t.Fatal("reverted signed payout rebroadcast")
	}
	// A later call with the same reverted evidence must not erase the journal.
	result, err = s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "reverted-repeat-1875", 10*time.Second, 1)
	if err == nil && result.Resolved != 0 {
		t.Fatalf("reverted payout confirmed on retry: %+v", result)
	}
	assertPendingWithoutProof320(t, s, claim)
}

// Iter1876: the heartbeat path is subject to the same reverted receipt gate,
// including when the receipt is deeply finalized on the canonical chain.
func TestIter1876RenewingDeeplyFinalizedRevertCannotConfirm(t *testing.T) {
	s, claim, rpc := recoveryFixture817(t)
	defer s.Close()
	rpc.receipt.Status = types.ReceiptStatusFailed
	rpc.height = 100000
	rpc.receipt.BlockNumber = big.NewInt(100)
	result, err := s.ReconcileConfirmedSignedTransactionsRenewing348(context.Background(), rpc, 3, "reverted-1876", time.Second, 1)
	if err == nil && result.Resolved != 0 {
		t.Fatalf("finalized revert confirmed: %+v", result)
	}
	assertPendingWithoutProof320(t, s, claim)
	if rpc.sends != 0 {
		t.Fatal("reverted signed payout rebroadcast")
	}
}
