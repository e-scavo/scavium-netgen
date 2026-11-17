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

// This test deliberately closes and reopens the physical SQLite database
// between an ambiguous RPC result and a canonical final receipt. Recovery
// must not broadcast, requeue, or resolve the first observation.
func TestFencedRecovery809RestartAfterAmbiguousRPC(t *testing.T) {
	s, id := setupSendingRPC235(t)
	ctx := context.Background()
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	fence, err := s.AcquireReconciliationFence(ctx, "restart-ambiguous-809", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	unmined := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, unmined, id, 3, *fence); err == nil {
		t.Fatal("unmined transaction was resolved")
	}
	assertPendingWithoutProof320(t, s, id)
	if unmined.sends != 0 {
		t.Fatal("ambiguous RPC caused broadcast")
	}
	// Simulate the previous process lease expiring before the new operator starts.
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	assertPendingWithoutProof320(t, reopened, id)
	var hash string
	if err := reopened.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	mined := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	renewed, err := reopened.AcquireReconciliationFence(ctx, "restart-confirmed-809", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, mined, id, 3, *renewed); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	var proofs int
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("proofs=%d err=%v", proofs, err)
	}
	if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, mined, id, 3, *renewed); err == nil {
		t.Fatal("duplicate confirmation accepted")
	}
	if mined.sends != 0 {
		t.Fatal("restart recovery broadcast a payout")
	}
}

// A receipt on an orphaned block must not be promoted to confirmed across
// the same recovery entrypoint, even when the provider reports enough depth.
func TestFencedRecovery809RejectsOrphanReceipt(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "orphan-809", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	canonical := &types.Header{Number: big.NewInt(100)}
	orphan := &types.Header{Number: big.NewInt(100), Extra: []byte("orphan")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: canonical, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: orphan.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *fence); err == nil {
		t.Fatal("orphaned receipt resolved")
	}
	assertPendingWithoutProof320(t, s, id)
	if rpc.sends != 0 {
		t.Fatal("orphaned receipt caused broadcast")
	}
}
