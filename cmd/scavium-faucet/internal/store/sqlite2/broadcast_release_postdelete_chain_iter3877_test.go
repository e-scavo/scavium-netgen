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

type postDeleteChain3877 struct {
	chainReader2703
	reads             int
	switchAfterDelete bool
	failAfterDelete   bool
}

func (r *postDeleteChain3877) ChainID(context.Context) (*big.Int, error) {
	r.reads++
	// Inspect reads twice; release reads twice before DELETE, once after.
	if r.reads >= 5 {
		if r.failAfterDelete {
			return nil, errors.New("late chain RPC outage")
		}
		if r.switchAfterDelete {
			return big.NewInt(1), nil
		}
	}
	return big.NewInt(31337), nil
}
func TestBroadcast3877PostDeleteChainSwitchRollsBack(t *testing.T) {
	for _, tc := range []struct {
		name             string
		switched, failed bool
	}{
		{"chain-switch", true, false}, {"rpc-failure", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "chain.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, raw, sender := signedFixture93(t, 3877)
			id := "postdelete-chain-3877"
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 3877, sender, 31337); err != nil {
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
			rpc := &postDeleteChain3877{chainReader2703: chainReader2703{receipt: receipt, header: header, head: 12}, switchAfterDelete: tc.switched, failAfterDelete: tc.failed}
			err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, rpc, 3)
			if err == nil {
				t.Fatal("released RPC marker after late chain change")
			}
			if tc.failed && !strings.Contains(err.Error(), "late chain RPC outage") {
				t.Fatalf("lost RPC cause: %v", err)
			}
			var count int
			if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 1 {
				t.Fatalf("marker=%d err=%v", count, err)
			}
			rpc.reads = 0
			rpc.switchAfterDelete = false
			rpc.failAfterDelete = false
			if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, rpc, 3); err != nil {
				t.Fatalf("stable recovery: %v", err)
			}
			if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("marker=%d err=%v", count, err)
			}
		})
	}
}
