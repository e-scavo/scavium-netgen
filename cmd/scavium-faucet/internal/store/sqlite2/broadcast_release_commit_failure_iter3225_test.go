package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter3225: a failure in the durable marker-delete transaction must not
// transfer authority to reconciliation, even when the RPC receipt is canonical.
// A later operator retry can complete the handoff after the fault is removed.
func TestBroadcast3225ReleaseDeleteFailureRetainsBarrier(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "commit-failure.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 3225)
	const id = "handoff-commit-failure-3225"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 3225, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	s.broadcastLockMu.Lock()
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	s.broadcastLockMu.Unlock()
	header := &types.Header{Number: big.NewInt(100)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	reader := &switchingBroadcastChain2742{chainReader2703: chainReader2703{receipt: receipt, header: header, head: 105}, chainID: 31337}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER fail_broadcast_release_3225 BEFORE DELETE ON broadcast_inflight BEGIN SELECT RAISE(ABORT,'simulated durable delete failure'); END`); err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err == nil {
		t.Fatal("release accepted failed durable delete")
	}
	var barriers, unresolved int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&barriers); err != nil || barriers != 1 {
		t.Fatalf("lost RPC barrier after rollback: %d %v", barriers, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil || unresolved != 1 {
		t.Fatalf("lost signed journal after rollback: %d %v", unresolved, err)
	}
	if lease, leaseErr := s.AcquireReconciliationFence(ctx, "unsafe-3225", 30_000_000_000); leaseErr == nil {
		_ = s.ReleaseReconciliationFence(ctx, *lease)
		t.Fatal("reconciliation acquired authority despite failed release")
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER fail_broadcast_release_3225`); err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err != nil {
		t.Fatalf("retry verified handoff: %v", err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&barriers); err != nil || barriers != 0 {
		t.Fatalf("marker after retry: %d %v", barriers, err)
	}
}
