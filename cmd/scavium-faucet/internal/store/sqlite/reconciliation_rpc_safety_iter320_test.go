package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The second RPC inspection must not authorize a different canonical receipt.
type changingReceiptRPC320 struct {
	*reconciliationRPC86
	reads int
}

func (r *changingReceiptRPC320) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	r.reads++
	receipt, err := r.reconciliationRPC86.TransactionReceipt(ctx, hash)
	if err != nil || receipt == nil {
		return receipt, err
	}
	clone := *receipt
	if r.reads >= 2 {
		clone.BlockHash = common.HexToHash("0xdeadbeef")
	}
	return &clone, nil
}
func assertPendingWithoutProof320(t *testing.T, s *Store, id string) {
	t.Helper()
	var status string
	if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	var proofs int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&proofs); err != nil || proofs != 0 {
		t.Fatalf("proofs=%d err=%v", proofs, err)
	}
}
func TestFencedRPCRecoveryRejectsChangedReceipt320(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "changing-receipt-320", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRow(`SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	base := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	rpc := &changingReceiptRPC320{reconciliationRPC86: base}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *fence); err == nil {
		t.Fatal("accepted changed canonical receipt")
	}
	if rpc.reads < 2 {
		t.Fatalf("expected two RPC inspections, got %d", rpc.reads)
	}
	assertPendingWithoutProof320(t, s, id)
	if base.sends != 0 {
		t.Fatal("recovery broadcast a transaction")
	}
}
func TestFencedRPCRecoveryRejectsInsufficientFinality320(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "insufficient-320", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRow(`SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 101, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *fence); err == nil {
		t.Fatal("accepted insufficient finality")
	}
	assertPendingWithoutProof320(t, s, id)
	if rpc.sends != 0 {
		t.Fatal("recovery broadcast a transaction")
	}
}
func TestFencedRPCRecoveryRejectsExpiredLease320(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "expired-320", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *fence); err == nil {
		t.Fatal("accepted expired fence")
	}
	assertPendingWithoutProof320(t, s, id)
	if rpc.sends != 0 {
		t.Fatal("recovery broadcast a transaction")
	}
}

func TestFencedRPCRecoveryRejectsRevertedReceipt320(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "reverted-320", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRow(`SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusFailed, GasUsed: 21000}}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *fence); err == nil {
		t.Fatal("accepted reverted receipt")
	}
	assertPendingWithoutProof320(t, s, id)
	if rpc.sends != 0 {
		t.Fatal("recovery broadcast a transaction")
	}
}
