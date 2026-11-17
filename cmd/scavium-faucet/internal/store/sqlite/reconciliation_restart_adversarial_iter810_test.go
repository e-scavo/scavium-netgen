package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The two canonical reads may agree on transaction, block, status and gas
// while disagreeing on logs. This is not an authoritative confirmation.
type changingLogsRPC810 struct {
	*reconciliationRPC86
	reads int
}

func (r *changingLogsRPC810) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	receipt, err := r.reconciliationRPC86.TransactionReceipt(ctx, hash)
	if err != nil || receipt == nil {
		return receipt, err
	}
	r.reads++
	clone := *receipt
	if r.reads >= 2 {
		clone.Logs = []*types.Log{{Address: common.HexToAddress("0x1234"), Topics: []common.Hash{common.HexToHash("0x5678")}, Data: []byte{1, 2, 3}}}
	}
	return &clone, nil
}
func TestFencedRecovery810RejectsChangedLogsBetweenRPCReads(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "changing-logs-810", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	base := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	rpc := &changingLogsRPC810{reconciliationRPC86: base}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *fence); err == nil {
		t.Fatal("changed receipt logs accepted")
	}
	if rpc.reads < 2 {
		t.Fatalf("expected repeated receipt inspection, got %d", rpc.reads)
	}
	assertPendingWithoutProof320(t, s, id)
	if base.sends != 0 {
		t.Fatal("recovery rebroadcast payout")
	}
}

// After a physical SQLite restart, an expired operator generation must never
// resolve a claim even when RPC reports a fully canonical successful receipt.
func TestFencedRecovery810RejectsStaleGenerationAfterRestart(t *testing.T) {
	s, id := setupSendingRPC235(t)
	ctx := context.Background()
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	stale, err := s.AcquireReconciliationFence(ctx, "stale-810", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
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
	current, err := reopened.AcquireReconciliationFence(ctx, "fresh-810", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if current.Generation <= stale.Generation {
		t.Fatalf("generation did not advance: old=%d new=%d", stale.Generation, current.Generation)
	}
	var hash string
	if err := reopened.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *stale); err == nil {
		t.Fatal("stale generation resolved payment")
	}
	assertPendingWithoutProof320(t, reopened, id)
	if rpc.sends != 0 {
		t.Fatal("stale recovery rebroadcast payout")
	}
	if err := reopened.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *current); err != nil {
		t.Fatalf("current generation failed: %v", err)
	}
	var status string
	if err := reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("status=%q err=%v", status, err)
	}
}

// The bounded operator batch must inherit the same full receipt evidence
// comparison as the direct fenced recovery path.
func TestFencedRecovery810BatchRejectsChangedLogs(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "batch-changing-logs-810", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	base := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	rpc := &changingLogsRPC810{reconciliationRPC86: base}
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 10)
	if err == nil {
		t.Fatalf("batch accepted changed receipt logs: %+v", summary)
	}
	if summary.Resolved != 0 {
		t.Fatalf("batch reported resolved claim: %+v", summary)
	}
	if rpc.reads < 2 {
		t.Fatalf("expected two receipt reads, got %d", rpc.reads)
	}
	assertPendingWithoutProof320(t, s, id)
	if base.sends != 0 {
		t.Fatal("batch rebroadcast payout")
	}
}
