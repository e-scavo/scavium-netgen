package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

type switchingBroadcastChain2742 struct {
	chainReader2703
	chainID     int64
	nextChainID int64
	calls       int
}

func (r *switchingBroadcastChain2742) ChainID(context.Context) (*big.Int, error) {
	r.calls++
	if r.calls >= 2 && r.nextChainID != 0 {
		return big.NewInt(r.nextChainID), nil
	}
	return big.NewInt(r.chainID), nil
}

func TestBroadcast2742ChainSwitchCannotReleaseOrphanBarrier(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "switch.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 2742)
	id := "chain-switch-2742"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 2742, sender, 31337); err != nil {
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
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, rpc, 3); err == nil {
		t.Fatal("wrong chain authorized recovery")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("marker lost: %d %v", n, err)
	}
	rpc.chainID = 31337
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, rpc, 3); err != nil {
		t.Fatal(err)
	}
}

func TestBroadcast2743ChainSwitchDuringFinalInspectionRetainsBarrier(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "switch-final.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 2743)
	id := "chain-switch-2743"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 2743, sender, 31337); err != nil {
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
	rpc := &switchingBroadcastChain2742{chainReader2703: chainReader2703{receipt: receipt, header: header, head: 12}, chainID: 31337, nextChainID: 1}
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, rpc, 3); err == nil {
		t.Fatal("chain switch during final inspection authorized recovery")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("marker lost: %d %v", n, err)
	}
	rpc.calls = 0
	rpc.nextChainID = 31337
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, rpc, 3); err != nil {
		t.Fatal(err)
	}
}
