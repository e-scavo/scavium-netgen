package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

type publishedBroadcast6488_18 struct {
	chainReader2703
	published  common.Hash
	secondHash common.Hash
	reads      int
}

func (r *publishedBroadcast6488_18) CanonicalRPCBlockByNumber6488_18(_ context.Context, n *big.Int) (chain.CanonicalRPCBlock6488_18, error) {
	r.reads++
	published := r.published
	if r.reads > 1 && r.secondHash != (common.Hash{}) {
		published = r.secondHash
	}
	return chain.CanonicalRPCBlock6488_18{Hash: published, Header: types.CopyHeader(r.header)}, nil
}

func Test648818BroadcastEvidenceRequiresStablePublishedBesuBlock(t *testing.T) {
	for _, tc := range []struct {
		name  string
		drift common.Hash
		final bool
	}{
		{"stable-published-block", common.Hash{}, true},
		{"hash-change-after-first-read", common.HexToHash("0x9090"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			store, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "published-6488-18.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			hash, signed, sender := signedFixture93(t, 648818)
			claim := "published-bft-6488-18"
			if _, err = store.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err = store.PrepareSignedTransaction(ctx, claim, hash, signed, 648818, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if err = store.BeginSignedBroadcast(ctx, claim, hash); err != nil {
				t.Fatal(err)
			}
			h := &types.Header{Number: big.NewInt(100), Difficulty: big.NewInt(1), Extra: []byte("BFT seal")}
			published := common.HexToHash("0xc55c135a81a783b481684bacbf79f7cbd8cf07258fcd6bc46706f2bf1dbcd95f")
			if h.Hash() == published {
				t.Fatal("fixture must require published hash")
			}
			receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: published, Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
			rpc := &publishedBroadcast6488_18{chainReader2703: chainReader2703{receipt: receipt, header: h, head: 103}, published: published, secondHash: tc.drift}
			ev, err := store.InspectBroadcastChainEvidence2703(ctx, rpc, 3)
			if tc.final && (err != nil || !ev.Canonical || !ev.FinalitySatisfied) {
				t.Fatalf("stable published evidence rejected %+v err=%v", ev, err)
			}
			if !tc.final && (err == nil || ev.FinalitySatisfied) {
				t.Fatalf("changed published hash accepted %+v err=%v", ev, err)
			}
			if rpc.reads < 2 {
				t.Fatalf("expected repeated canonical published hash reads, got %d", rpc.reads)
			}
			var barriers int
			if err := store.db.QueryRowContext(ctx, "SELECT count(*) FROM broadcast_inflight").Scan(&barriers); err != nil || barriers != 1 {
				t.Fatalf("RPC barrier altered %d %v", barriers, err)
			}
		})
	}
}
