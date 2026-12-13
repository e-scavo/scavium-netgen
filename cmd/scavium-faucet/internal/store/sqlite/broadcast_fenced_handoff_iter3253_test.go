package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter3253: a released RPC marker grants no reconciliation authority by itself.
// A separately acquired, generation-pinned lease is required for the durable
// ACK. Restarting the store cannot resurrect an already released lease.
func TestBroadcast3253RestartFencedOperatorAck(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "handoff-fenced.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 3253)
	const id = "handoff-fenced-3253"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 3253, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err := s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	s.broadcastLockMu.Lock()
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	s.broadcastLockMu.Unlock()
	header := &types.Header{Number: big.NewInt(100)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	releaseRPC := &switchingBroadcastChain2742{chainReader2703: chainReader2703{receipt: receipt, header: header, head: 105}, chainID: 31337}
	if err := s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, releaseRPC, 3); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	chainRPC := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: receipt}
	lease, err := s.AcquireReconciliationFence(ctx, "operator-3253", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	// The old lease cannot be replaced while still live, even by a successor.
	if replacement, e := s.AcquireReconciliationFence(ctx, "successor-3253", time.Minute); e == nil {
		_ = s.ReleaseReconciliationFence(ctx, *replacement)
		t.Fatal("overlapping reconciliation authority")
	}
	chainRPC.height = 101
	immature, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, chainRPC, 3, *lease, 1)
	if err != nil {
		t.Fatal(err)
	}
	if immature.Resolved != 0 {
		t.Fatalf("immature receipt resolved: %+v", immature)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("premature ACK %q %v", status, err)
	}
	// Iter3254: even under a valid lease, disappearance and reversion of
	// the receipt cannot turn the handoff into an ACK. Reconciliation may
	// return unresolved without error, but durable state must stay sending.
	chainRPC.height = 105
	savedReceipt := chainRPC.receipt
	chainRPC.receipt = nil
	missing, _ := s.ReconcileConfirmedSignedTransactionsFenced(ctx, chainRPC, 3, *lease, 1)
	if missing.Resolved != 0 {
		t.Fatalf("missing receipt resolved: %+v", missing)
	}
	chainRPC.receipt = savedReceipt
	chainRPC.receipt.Status = types.ReceiptStatusFailed
	reverted, _ := s.ReconcileConfirmedSignedTransactionsFenced(ctx, chainRPC, 3, *lease, 1)
	if reverted.Resolved != 0 {
		t.Fatalf("reverted receipt resolved: %+v", reverted)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("unsafe fenced ACK %q %v", status, err)
	}
	chainRPC.receipt.Status = types.ReceiptStatusSuccessful
	result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, chainRPC, 3, *lease, 1)
	if err != nil || result.Resolved != 1 {
		t.Fatalf("fenced ACK %+v %v", result, err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *lease); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, chainRPC, 3, *lease, 1); err == nil {
		t.Fatal("released authority survived restart")
	}
	next, err := s.AcquireReconciliationFence(ctx, "successor-3253", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, chainRPC, 3, *next, 1)
	if err != nil || again.Inspected != 0 || again.Resolved != 0 {
		t.Fatalf("replayed ACK %+v %v", again, err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *next); err != nil {
		t.Fatal(err)
	}
	var pending, resolved, barriers int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, id).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&barriers); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if pending != 0 || resolved != 1 || barriers != 0 || status != "confirmed" || chainRPC.sends != 0 {
		t.Fatalf("durable handoff pending=%d resolved=%d barrier=%d status=%q broadcasts=%d", pending, resolved, barriers, status, chainRPC.sends)
	}
}
