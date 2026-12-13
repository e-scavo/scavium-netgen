package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter3883: a verified RPC barrier handoff must survive a process restart and
// allow fenced reconciliation exactly once, without rebroadcasting the payment.
func TestBroadcast3883ReleaseRestartFencedReconcile(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "handoff.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 3883)
	const claim = "handoff-reconcile-3883"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, hash, raw, 3883, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, claim, hash); err != nil {
		t.Fatal(err)
	}
	s.broadcastLockMu.Lock()
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	s.broadcastLockMu.Unlock()
	header := &types.Header{Number: big.NewInt(100)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: receipt}
	if err = s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, rpc, 3); err != nil {
		t.Fatalf("release: %v", err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	for iteration := 0; iteration < 2; iteration++ {
		reopened, e := Open(path)
		if e != nil {
			t.Fatal(e)
		}
		fence, e := reopened.AcquireReconciliationFence(ctx, "handoff-3883", 20*time.Second)
		if e != nil {
			t.Fatal(e)
		}
		summary, e := reopened.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
		if e != nil {
			t.Fatalf("reconcile %d: %v", iteration, e)
		}
		if iteration == 0 && (summary.Resolved != 1 || summary.Inspected != 1) {
			t.Fatalf("first reconciliation: %+v", summary)
		}
		if iteration == 1 && (summary.Resolved != 0 || summary.Inspected != 0) {
			t.Fatalf("replayed reconciliation: %+v", summary)
		}
		var status string
		var unresolved, proofs, barriers int
		if e = reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); e != nil {
			t.Fatal(e)
		}
		if e = reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); e != nil {
			t.Fatal(e)
		}
		if e = reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); e != nil {
			t.Fatal(e)
		}
		if e = reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&barriers); e != nil {
			t.Fatal(e)
		}
		if status != "confirmed" || unresolved != 0 || proofs != 1 || barriers != 0 || rpc.sends != 0 {
			t.Fatalf("state after restart %d: %s %d %d %d sends=%d", iteration, status, unresolved, proofs, barriers, rpc.sends)
		}
		if e = reopened.ReleaseReconciliationFence(ctx, *fence); e != nil {
			t.Fatal(e)
		}
		if e = reopened.Close(); e != nil {
			t.Fatal(e)
		}
	}
}

// Iter3884: a failed handoff must not allow reconciliation to acquire the
// fence; after removing the durable fault, the same signed payment can be
// transferred and reconciled exactly once across a reopened database.
func TestBroadcast3884FailedHandoffThenRestartReconcile(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "failed-handoff.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 3884)
	const claim = "handoff-retry-3884"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, hash, raw, 3884, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, claim, hash); err != nil {
		t.Fatal(err)
	}
	s.broadcastLockMu.Lock()
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	s.broadcastLockMu.Unlock()
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER reject_handoff_3884 BEFORE DELETE ON broadcast_inflight BEGIN SELECT RAISE(ABORT,'forced rollback'); END`); err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, rpc, 3); err == nil {
		t.Fatal("handoff accepted failed commit")
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if fence, e := reopened.AcquireReconciliationFence(ctx, "unsafe-3884", 20*time.Second); e == nil {
		_ = reopened.ReleaseReconciliationFence(ctx, *fence)
		t.Fatal("acquired fence while RPC barrier active")
	}
	if _, err = reopened.db.ExecContext(ctx, `DROP TRIGGER reject_handoff_3884`); err != nil {
		t.Fatal(err)
	}
	if err = reopened.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, rpc, 3); err != nil {
		t.Fatal(err)
	}
	if err = reopened.Close(); err != nil {
		t.Fatal(err)
	}
	final, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer final.Close()
	fence, err := final.AcquireReconciliationFence(ctx, "recovered-3884", 20*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	summary, err := final.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Resolved != 1 || rpc.sends != 0 {
		t.Fatalf("unexpected recovered result: %+v sends=%d", summary, rpc.sends)
	}
	var proofs int
	if err = final.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("proof count=%d err=%v", proofs, err)
	}
}
