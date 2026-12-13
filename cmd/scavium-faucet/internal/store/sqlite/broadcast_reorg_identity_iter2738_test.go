package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2739: the RPC provider may return a valid canonical header for BOTH
// inclusions. A fixed-header fake would reject the second receipt for an
// unrelated reason and fail to exercise the identity pinning introduced 2738.
type movingCanonical2739 struct {
	*changingReceipt2736
	first, secondHeader *types.Header
}

func (r *movingCanonical2739) HeaderByNumber(_ context.Context, number *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(r, &header6565, &err6565)
	if number.Cmp(r.first.Number) == 0 {
		return r.first, nil
	}
	if number.Cmp(r.secondHeader.Number) == 0 {
		return r.secondHeader, nil
	}
	return nil, nil
}

var _ BroadcastRecoveryChainReader = (*movingCanonical2739)(nil)

// Iter2738: even a second canonical and successful receipt is not the same
// observation if the transaction moved to a different block during a reorg.
// The orphan barrier must remain until the evidence is stable across reads.
func TestBroadcast2738ChangedCanonicalInclusionRetainsBarrier(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "receipt-moved.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 2738)
	id := "reorg-2738"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 2738, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err := s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	s.releaseBroadcastProcessLock() // simulate sender process termination
	header1 := &types.Header{Number: big.NewInt(10)}
	header2 := &types.Header{Number: big.NewInt(11)}
	receipt1 := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: header1.Hash(), Status: types.ReceiptStatusSuccessful}
	receipt2 := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(11), BlockHash: header2.Hash(), Status: types.ReceiptStatusSuccessful}
	reader := &movingCanonical2739{changingReceipt2736: &changingReceipt2736{chainReader2703: chainReader2703{receipt: receipt1, header: header1, head: 15}, second: receipt2}, first: header1, secondHeader: header2}
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 3); err == nil {
		t.Fatal("moved receipt released barrier")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("barrier=%d err=%v", count, err)
	}
	reader.reads = 0
	reader.second = receipt1
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 3); err != nil {
		t.Fatal(err)
	}
}
