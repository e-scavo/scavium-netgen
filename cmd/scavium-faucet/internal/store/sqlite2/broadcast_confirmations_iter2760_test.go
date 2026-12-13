package sqlite

import (
	"context"
	"math"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2760-2761: an RPC head at the uint64 boundary must not wrap the
// confirmation count to zero, nor prevent a safe orphan barrier release.
func TestBroadcast2760MaxHeadDoesNotWrapConfirmations(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "max-head.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 2760)
	id := "max-head-2760"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 2760, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	s.broadcastLockMu.Lock()
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	s.broadcastLockMu.Unlock()
	header := &types.Header{Number: big.NewInt(1)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(1), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful}
	reader := chainReader2703{receipt: receipt, header: header, head: math.MaxUint64}
	evidence, err := s.InspectBroadcastChainEvidence2703(ctx, reader, math.MaxUint64)
	if err != nil || !evidence.FinalitySatisfied || evidence.Confirmations != math.MaxUint64 {
		t.Fatalf("max head: %+v err=%v", evidence, err)
	}
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, math.MaxUint64); err != nil {
		t.Fatalf("release at max head: %v", err)
	}
	var remaining int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("barrier remaining=%d err=%v", remaining, err)
	}
}

// Iter2762: a receipt included at the current head has exactly one
// confirmation, even when the head itself is MaxUint64.
func TestBroadcast2762MaxHeadSingleConfirmation(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "single.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 2762)
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('single-2762',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "single-2762", hash, raw, 2762, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, "single-2762", hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: new(big.Int).SetUint64(math.MaxUint64)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: new(big.Int).SetUint64(math.MaxUint64), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful}
	reader := chainReader2703{receipt: receipt, header: header, head: math.MaxUint64}
	evidence, err := s.InspectBroadcastChainEvidence2703(ctx, reader, 2)
	if err != nil || evidence.Confirmations != 1 || evidence.FinalitySatisfied {
		t.Fatalf("one confirmation: %+v err=%v", evidence, err)
	}
}

// Iter2763: the initial evidence check and final writer-epoch check must
// agree at the exact threshold, and a failed attempt must retain the marker.
func TestBroadcast2763ExactConfirmationThreshold(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "threshold.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 2763)
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('threshold-2763',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "threshold-2763", hash, raw, 2763, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, "threshold-2763", hash); err != nil {
		t.Fatal(err)
	}
	s.broadcastLockMu.Lock()
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	s.broadcastLockMu.Unlock()
	header := &types.Header{Number: big.NewInt(10)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful}
	reader := chainReader2703{receipt: receipt, header: header, head: 12}
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 4); err == nil {
		t.Fatal("released with only three confirmations")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("lost barrier: %d %v", count, err)
	}
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 3); err != nil {
		t.Fatalf("exact threshold: %v", err)
	}
}
