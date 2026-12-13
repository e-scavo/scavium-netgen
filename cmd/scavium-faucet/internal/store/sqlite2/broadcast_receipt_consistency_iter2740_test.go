package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2740-2741: a second successful, canonical-looking receipt must not
// silently change its execution evidence or its position inside the block.
func TestBroadcast2740ReceiptExecutionIdentityBetweenReads(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*types.Receipt)
	}{
		{"gas-used", func(r *types.Receipt) { r.GasUsed++ }},
		{"transaction-index", func(r *types.Receipt) { r.TransactionIndex++ }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "receipt.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, raw, sender := signedFixture93(t, 2740)
			id := "receipt-consistency-2740"
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 2740, sender, 31337); err != nil {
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
			original := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000, TransactionIndex: 2}
			changed := *original
			tc.mutate(&changed)
			reader := &changingReceipt2736{chainReader2703: chainReader2703{receipt: original, header: header, head: 12}, second: &changed}
			if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 3); err == nil {
				t.Fatal("changed receipt released marker")
			}
			var count int
			if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 1 {
				t.Fatalf("marker=%d err=%v", count, err)
			}
			reader.reads = 0
			reader.second = original
			if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 3); err != nil {
				t.Fatal(err)
			}
		})
	}
}
