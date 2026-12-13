package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter3889: the RPC barrier handoff is not a permanent finality certificate.
// A reorg after handoff but before fenced reconciliation must leave the
// signed journal unresolved, and a later canonical observation may resolve it.
func TestBroadcast3889PostHandoffReorgBeforeReconcile(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "handoff-reorg.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 3889)
	const claim = "handoff-reorg-3889"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, hash, raw, 3889, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, claim, hash); err != nil {
		t.Fatal(err)
	}
	s.broadcastLockMu.Lock()
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	s.broadcastLockMu.Unlock()
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("original")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err = s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, rpc, 3); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	fence, err := s.AcquireReconciliationFence(ctx, "operator-3889", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer s.ReleaseReconciliationFence(ctx, *fence)
	rpc.header = &types.Header{Number: big.NewInt(100), Extra: []byte("reorg")}
	summary, reconcileErr := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if summary.Resolved != 0 {
		t.Fatalf("reorg incorrectly confirmed: %+v %v", summary, reconcileErr)
	}
	var status string
	var pending, proofs int
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || pending != 1 || proofs != 0 || rpc.sends != 0 {
		t.Fatalf("unsafe reorg state status=%s pending=%d proofs=%d sends=%d", status, pending, proofs, rpc.sends)
	}
	rpc.header = header
	summary, err = s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err != nil || summary.Resolved != 1 {
		t.Fatalf("canonical recovery: %+v %v", summary, err)
	}
	summary, err = s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err != nil || summary.Resolved != 0 || rpc.sends != 0 {
		t.Fatalf("replayed recovery: %+v %v sends=%d", summary, err, rpc.sends)
	}
}
