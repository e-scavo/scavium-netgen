package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter1133: operator batch recovery must survive a real SIGKILL and never broadcast.
func TestFence1133SIGKILLBatchRecovery(t *testing.T) {
	path, id := setupKilledWriter1085(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	assertPendingWithoutProof320(t, s, id)
	if _, err = s.AcquireReconciliationFence(ctx, "premature-batch-1133", time.Minute); err == nil {
		t.Fatal("unexpired lease stolen")
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "batch-successor-1133", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *token, 10)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Inspected != 1 || summary.Resolved != 1 || summary.Unresolved != 0 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	if rpc.sends != 0 {
		t.Fatal("recovery broadcasted a payout")
	}
	assertSingleConfirmation1076(t, s, id)
}

// Iter1134: a pre-crash generation cannot authorize batch recovery after takeover.
func TestFence1134SIGKILLStaleBatchGeneration(t *testing.T) {
	path, id := setupKilledWriter1085(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	var stale ReconciliationFence
	var expiry string
	if err = s.db.QueryRowContext(ctx, `SELECT generation,owner,expires_at FROM reconciliation_fence WHERE id=1`).Scan(&stale.Generation, &stale.Owner, &expiry); err != nil {
		t.Fatal(err)
	}
	stale.ExpiresAt, err = time.Parse(time.RFC3339Nano, expiry)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	winner, err := s.AcquireReconciliationFence(ctx, "batch-winner-1134", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if _, err = s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, stale, 10); err == nil {
		t.Fatal("stale batch generation accepted")
	}
	assertPendingWithoutProof320(t, s, id)
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *winner, 10)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Resolved != 1 || rpc.sends != 0 {
		t.Fatalf("bad recovery: %+v sends=%d", summary, rpc.sends)
	}
	assertSingleConfirmation1076(t, s, id)
}

// Iter1135: a batch cannot commit a receipt whose block is no longer canonical.
func TestFence1135SIGKILLBatchReorgRecovery(t *testing.T) {
	path, id := setupKilledWriter1085(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "batch-reorg-1135", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	orphan := &types.Header{Number: big.NewInt(100)}
	canonical := &types.Header{Number: big.NewInt(100), Extra: []byte("canonical-batch-1135")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: canonical, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: orphan.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *token, 10)
	if err != nil && summary.Resolved != 0 {
		t.Fatalf("orphan resolved: %+v %v", summary, err)
	}
	if summary.Resolved != 0 {
		t.Fatalf("orphan resolved: %+v", summary)
	}
	assertPendingWithoutProof320(t, s, id)
	rpc.receipt.BlockHash = canonical.Hash()
	summary, err = s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *token, 10)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Resolved != 1 || rpc.sends != 0 {
		t.Fatalf("bad canonical recovery: %+v sends=%d", summary, rpc.sends)
	}
	assertSingleConfirmation1076(t, s, id)
}
