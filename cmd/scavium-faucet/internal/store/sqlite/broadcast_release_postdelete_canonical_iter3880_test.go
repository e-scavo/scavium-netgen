package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type postDeleteCanonical3880 struct {
	chainReader2703
	receiptReads int
	headerReads  int
	badReceipt   bool
	badHeader    bool
	receiptError bool
	headerError  bool
}

func (r *postDeleteCanonical3880) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	r.receiptReads++
	if r.receiptReads >= 4 {
		if r.receiptError {
			return nil, errors.New("late receipt outage")
		}
		if r.badReceipt {
			changed := *r.receipt
			changed.BlockHash = common.HexToHash("0x1234")
			return &changed, nil
		}
	}
	return r.chainReader2703.TransactionReceipt(ctx, hash)
}
func (r *postDeleteCanonical3880) HeaderByNumber(ctx context.Context, number *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(r, &header6565, &err6565)
	r.headerReads++
	if r.headerReads >= 4 {
		if r.headerError {
			return nil, errors.New("late header outage")
		}
		if r.badHeader {
			return &types.Header{Number: number, Extra: []byte("late reorg")}, nil
		}
	}
	return r.chainReader2703.HeaderByNumber(ctx, number)
}
func TestBroadcast3880PostDeleteCanonicalReorgRollback(t *testing.T) {
	for _, scenario := range []string{"receipt-reorg", "header-reorg", "receipt-outage", "header-outage", "stable"} {
		t.Run(scenario, func(t *testing.T) {
			ctx := context.Background()
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "chain.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, raw, sender := signedFixture93(t, 3880)
			id := "postdelete-3880"
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 3880, sender, 31337); err != nil {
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
			rpc := &postDeleteCanonical3880{chainReader2703: chainReader2703{receipt: receipt, header: header, head: 12}, badReceipt: scenario == "receipt-reorg", badHeader: scenario == "header-reorg", receiptError: scenario == "receipt-outage", headerError: scenario == "header-outage"}
			err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, rpc, 3)
			if scenario == "stable" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil {
				t.Fatal("released barrier after late canonical failure")
			}
			if scenario == "receipt-outage" && !strings.Contains(err.Error(), "late receipt outage") {
				t.Fatalf("lost cause: %v", err)
			}
			if scenario == "header-outage" && !strings.Contains(err.Error(), "late header outage") {
				t.Fatalf("lost cause: %v", err)
			}
			var count int
			if e := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); e != nil {
				t.Fatal(e)
			}
			expected := 1
			if scenario == "stable" {
				expected = 0
			}
			if count != expected {
				t.Fatalf("marker=%d expected=%d", count, expected)
			}
			if scenario != "stable" {
				rpc.receiptReads = 0
				rpc.headerReads = 0
				rpc.badReceipt = false
				rpc.badHeader = false
				rpc.receiptError = false
				rpc.headerError = false
				if e := s.ReleaseVerifiedBroadcastBarrier2705(ctx, rpc, 3); e != nil {
					t.Fatalf("stable retry: %v", e)
				}
			}
		})
	}
}
