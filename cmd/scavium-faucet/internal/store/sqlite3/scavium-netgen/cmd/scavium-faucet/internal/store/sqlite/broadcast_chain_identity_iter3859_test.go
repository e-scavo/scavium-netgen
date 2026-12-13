package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

func TestBroadcast3859ChainIdentityBeforeAndAfterReceipt(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "chain-identity.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 3859)
	id := "chain-identity-3859"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 3859, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(10)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful}
	reader := chainReader2703{receipt: receipt, header: header, head: 12}
	for _, tc := range []struct {
		name          string
		first, second int64
		want          bool
	}{
		{"wrong-network", 1, 0, false}, {"network-switch", 31337, 1, false}, {"stable-network", 31337, 31337, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpc := &switchingBroadcastChain2742{chainReader2703: reader, chainID: tc.first, nextChainID: tc.second}
			ev, e := s.InspectBroadcastChainEvidence2703(ctx, rpc, 3)
			if tc.want && (e != nil || !ev.FinalitySatisfied) {
				t.Fatalf("valid evidence rejected: %+v %v", ev, e)
			}
			if !tc.want && e == nil {
				t.Fatalf("wrong network accepted: %+v", ev)
			}
			var count int
			if e = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); e != nil || count != 1 {
				t.Fatalf("RPC marker changed: %d %v", count, e)
			}
		})
	}
}
