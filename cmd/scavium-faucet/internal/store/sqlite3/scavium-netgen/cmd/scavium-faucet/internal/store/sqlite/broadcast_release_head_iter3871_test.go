package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// The first two head samples belong to the initial diagnostic inspection.
// The third is the release depth check; only the fourth rolls back.
type lateHead3871 struct {
	chainReader2703
	reads    int
	rollback bool
}

func (r *lateHead3871) BlockNumber(ctx context.Context) (uint64, error) {
	r.reads++
	if r.rollback && r.reads >= 4 {
		return 11, nil
	}
	return r.chainReader2703.BlockNumber(ctx)
}
func TestBroadcast3871LateHeadRollbackRetainsMarker(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "latehead.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 3871)
	id := "latehead-3871"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 3871, sender, 31337); err != nil {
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
	reader := &lateHead3871{chainReader2703: chainReader2703{receipt: receipt, header: header, head: 12}, rollback: true}
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 3); err == nil {
		t.Fatal("late head rollback released RPC barrier")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("barrier=%d err=%v", count, err)
	}
	reader.reads = 0
	reader.rollback = false
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 3); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("barrier=%d err=%v", count, err)
	}
}

// Iter3874: rollback after the DELETE, before SQLite commit, must undo the
// entire writer epoch. The first four head reads remain stable.
type postDeleteHead3874 struct {
	chainReader2703
	reads    int
	rollback bool
	fail     bool
}

func (r *postDeleteHead3874) BlockNumber(ctx context.Context) (uint64, error) {
	r.reads++
	if r.fail && r.reads >= 5 {
		return 0, errors.New("post-delete head RPC unavailable")
	}
	if r.rollback && r.reads >= 5 {
		return 11, nil
	}
	return r.chainReader2703.BlockNumber(ctx)
}
func TestBroadcast3874PostDeleteHeadRollbackRestoresBarrier(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "postdelete.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 3874)
	id := "postdelete-3874"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 3874, sender, 31337); err != nil {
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
	rpc := &postDeleteHead3874{chainReader2703: chainReader2703{receipt: receipt, header: header, head: 12}, rollback: true}
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, rpc, 3); err == nil {
		t.Fatal("accepted post-delete head rollback")
	}
	if rpc.reads != 5 {
		t.Fatalf("head reads=%d want 5", rpc.reads)
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("barrier=%d err=%v", count, err)
	}
	rpc.reads = 0
	rpc.rollback = false
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, rpc, 3); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("barrier=%d err=%v", count, err)
	}
}

func TestBroadcast3875PostDeleteRPCFailureRestoresBarrier(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "postdelete-error.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 3875)
	id := "postdelete-3875"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 3875, sender, 31337); err != nil {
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
	rpc := &postDeleteHead3874{chainReader2703: chainReader2703{receipt: &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful}, header: header, head: 12}, fail: true}
	err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, rpc, 3)
	if err == nil || !strings.Contains(err.Error(), "post-delete head RPC unavailable") {
		t.Fatalf("RPC error lost: %v", err)
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("barrier=%d err=%v", count, err)
	}
}
