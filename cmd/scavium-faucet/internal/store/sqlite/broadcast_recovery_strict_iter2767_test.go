package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2767-2769: an orphaned signed RPC marker cannot be released by a
// provider on another chain; a stable canonical provider can release it,
// without resolving the journal or acknowledging a payout.
func TestBroadcast2767StrictRecoveryChainIdentityAndNoImplicitAck(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "strict.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 2767)
	id := "strict-recovery-2767"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 2767, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	s.broadcastLockMu.Lock()
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	s.broadcastLockMu.Unlock()
	header := &types.Header{Number: big.NewInt(10)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful}
	rpc := &switchingBroadcastChain2742{chainReader2703: chainReader2703{receipt: receipt, header: header, head: 12}, chainID: 1}
	if err = s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, rpc, 3); err == nil {
		t.Fatal("wrong chain released marker")
	}
	var markers int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&markers); err != nil || markers != 1 {
		t.Fatalf("barrier changed: %d %v", markers, err)
	}
	rpc.chainID = 31337
	if err = s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, rpc, 3); err != nil {
		t.Fatal(err)
	}
	var status string
	var pending, txCount int
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, id).Scan(&txCount); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || pending != 1 || txCount != 0 {
		t.Fatalf("release must not ACK: %s %d %d", status, pending, txCount)
	}
}
