package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"path/filepath"
	"testing"
)

func TestBroadcast2705FinalizedRecoveryReleasePreservesJournal(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "release.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	hash, raw, sender := signedFixture93(t, 44)
	id := "release-2705"
	if _, err = first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = first.PrepareSignedTransaction(ctx, id, hash, raw, 44, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = first.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(10)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful}
	evidence, err := second.InspectBroadcastChainEvidence2703(ctx, chainReader2703{receipt: receipt, header: header, head: 12}, 3)
	if err != nil {
		t.Fatal(err)
	}
	_ = evidence
	if err = second.ReleaseVerifiedBroadcastBarrier2705(ctx, chainReader2703{receipt: receipt, header: header, head: 11}, 3); err == nil {
		t.Fatal("weak evidence released barrier")
	}
	if err = second.ReleaseVerifiedBroadcastBarrier2705(ctx, chainReader2703{receipt: receipt, header: header, head: 12}, 3); err == nil {
		t.Fatal("live RPC released barrier")
	}
	// Simulate the kernel releasing the lock after an abrupt process death.
	// Close() is intentionally forbidden while a live RPC owns this lock.
	first.broadcastLockMu.Lock()
	unlockBroadcastFile(first.broadcastLock)
	first.broadcastLock = nil
	first.broadcastLockMu.Unlock()
	if err = first.Close(); err != nil {
		t.Fatal(err)
	}
	if err = second.ReleaseVerifiedBroadcastBarrier2705(ctx, chainReader2703{receipt: receipt, header: header, head: 12}, 3); err != nil {
		t.Fatal(err)
	}
	if err = second.ReleaseVerifiedBroadcastBarrier2705(ctx, chainReader2703{receipt: receipt, header: header, head: 12}, 3); err == nil {
		t.Fatal("repeated release succeeded")
	}
	var barriers, pending int
	if err = second.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&barriers); err != nil {
		t.Fatal(err)
	}
	if err = second.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if barriers != 0 || pending != 1 {
		t.Fatalf("barrier=%d pending=%d", barriers, pending)
	}
}
