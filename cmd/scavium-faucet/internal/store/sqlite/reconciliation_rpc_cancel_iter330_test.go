package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// cancelAfterReceipt330 models a context canceled by an RPC transport after
// returning a receipt. The second canonical read must not authorize a write.
type cancelAfterReceipt330 struct {
	*reconciliationRPC86
	cancel context.CancelFunc
	reads  int
}

func (r *cancelAfterReceipt330) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	receipt, err := r.reconciliationRPC86.TransactionReceipt(ctx, hash)
	r.reads++
	if r.reads == 2 {
		r.cancel()
	}
	return receipt, err
}
func TestFencedRPCRecoveryCancelledAfterFreshReceipt330(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fence, err := s.AcquireReconciliationFence(ctx, "cancel-fresh-330", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	base := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	rpc := &cancelAfterReceipt330{reconciliationRPC86: base, cancel: cancel}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *fence); err == nil {
		t.Fatal("confirmed despite cancelled context")
	}
	if rpc.reads != 2 {
		t.Fatalf("expected two receipt reads, got %d", rpc.reads)
	}
	assertPendingWithoutProof320(t, s, id)
	if base.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
func TestFencedRecoveryRejectsTypedNilClient329(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "nil-client-329", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var rpc *reconciliationRPC86
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *fence); err == nil {
		t.Fatal("accepted typed nil RPC")
	}
	if _, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1); err == nil {
		t.Fatal("accepted typed nil RPC batch")
	}
	assertPendingWithoutProof320(t, s, id)
}
