package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter3886: an operator-confirmed signed transfer must remain terminal after
// restarting SQLite. A delayed sender ACK cannot create a second payout row.
func TestBroadcast3886ReconciledClaimRejectsDelayedSenderAck(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "terminal.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 3886)
	const claim = "handoff-terminal-3886"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, hash, raw, 3886, sender, 31337); err != nil {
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
	fence, err := s.AcquireReconciliationFence(ctx, "operator-3886", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err != nil || result.Resolved != 1 {
		t.Fatalf("reconcile %+v: %v", result, err)
	}
	if err = s.ReleaseReconciliationFence(ctx, *fence); err != nil {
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
	for retry := 0; retry < 3; retry++ {
		if err = s.Ack(ctx, claim, domain.Transaction{Hash: hash}); err == nil {
			t.Fatalf("delayed sender ACK %d modified reconciled claim", retry)
		}
	}
	var status string
	var transactions, proofs, unresolved int
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, claim).Scan(&transactions); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" || proofs != 1 || unresolved != 0 || rpc.sends != 0 {
		t.Fatalf("terminal state status=%s transactions=%d proofs=%d unresolved=%d sends=%d", status, transactions, proofs, unresolved, rpc.sends)
	}
}
