package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter3892: two independent SQLite handles cannot acquire competing operator leases; the
// operator reconciliation lease is validated by owner and generation. The successor
// may replay the completed journal but must not confirm or send twice.
func TestBroadcast3892HandoffCompetingSQLiteHandles(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "handoff-competing.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	hash, raw, sender := signedFixture93(t, 3892)
	const claim = "handoff-competing-3892"
	if _, err = first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = first.PrepareSignedTransaction(ctx, claim, hash, raw, 3892, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = first.BeginSignedBroadcast(ctx, claim, hash); err != nil {
		t.Fatal(err)
	}
	first.broadcastLockMu.Lock()
	unlockBroadcastFile(first.broadcastLock)
	first.broadcastLock = nil
	first.broadcastLockMu.Unlock()
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err = first.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, rpc, 3); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	owner, err := first.AcquireReconciliationFence(ctx, "operator-a-3892", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if contender, contenderErr := second.AcquireReconciliationFence(ctx, "operator-b-3892", time.Minute); contenderErr == nil || contender != nil {
		t.Fatalf("second operator acquired active fence: %+v %v", contender, contenderErr)
	}
	forged := *owner
	forged.Owner = "operator-b-3892"
	if summary, e := second.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, forged, 1); e == nil || summary.Resolved != 0 {
		t.Fatalf("foreign operator accepted owner fence: %+v %v", summary, e)
	}
	summary, err := first.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *owner, 1)
	if err != nil || summary.Resolved != 1 {
		t.Fatalf("owner reconciliation: %+v %v", summary, err)
	}
	if err = first.ReleaseReconciliationFence(ctx, *owner); err != nil {
		t.Fatal(err)
	}
	successor, err := second.AcquireReconciliationFence(ctx, "operator-b-3892", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer second.ReleaseReconciliationFence(ctx, *successor)
	if stale, staleErr := first.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *owner, 1); staleErr == nil || stale.Resolved != 0 {
		t.Fatalf("retired owner accepted after lease handoff: %+v %v", stale, staleErr)
	}
	summary, err = second.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *successor, 1)
	if err != nil || summary.Resolved != 0 || rpc.sends != 0 {
		t.Fatalf("successor replay: %+v %v sends=%d", summary, err, rpc.sends)
	}
	var status string
	var proofs int
	if err = second.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err = second.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" || proofs != 1 {
		t.Fatalf("invalid durable state: %s proofs=%d", status, proofs)
	}
}
