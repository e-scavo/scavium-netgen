package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The second receipt read happens inside the release writer epoch. A reorg
// observed there must retain the marker even if the first read was canonical.
type changingReceipt2736 struct {
	chainReader2703
	reads  int
	second *types.Receipt
}

func (r *changingReceipt2736) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	r.reads++
	if r.reads >= 2 {
		return r.second, nil
	}
	return r.chainReader2703.TransactionReceipt(ctx, hash)
}
func TestBroadcast2736ReorgBetweenInspectionsRetainsMarker(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "reorg.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 2736)
	id := "reorg-2736"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 2736, sender, 31337); err != nil {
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
	reader := &changingReceipt2736{chainReader2703: chainReader2703{receipt: receipt, header: header, head: 12}, second: nil}
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 3); err == nil {
		t.Fatal("reorg released marker")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("marker count=%d err=%v", count, err)
	}
	reader.reads = 0
	reader.second = receipt
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 3); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("marker count=%d err=%v", count, err)
	}
}

// A node can report fewer confirmations after the first successful inspection.
// Such a head regression must not authorize releasing an orphan marker.
type changingHead2737 struct {
	chainReader2703
	reads      int
	secondHead uint64
}

func (r *changingHead2737) BlockNumber(ctx context.Context) (uint64, error) {
	r.reads++
	if r.reads >= 2 {
		return r.secondHead, nil
	}
	return r.chainReader2703.BlockNumber(ctx)
}
func TestBroadcast2737HeadRegressionRetainsMarker(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "head.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 2737)
	id := "head-2737"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 2737, sender, 31337); err != nil {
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
	reader := &changingHead2737{chainReader2703: chainReader2703{receipt: receipt, header: header, head: 12}, secondHead: 11}
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 3); err == nil {
		t.Fatal("insufficient second confirmations released marker")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("marker count=%d err=%v", count, err)
	}
	reader.reads = 0
	reader.secondHead = 12
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 3); err != nil {
		t.Fatal(err)
	}
}
