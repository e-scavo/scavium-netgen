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

type driftingHead3868 struct {
	chainReader2703
	calls    int
	rollback bool
	fail     bool
}

func (r *driftingHead3868) BlockNumber(ctx context.Context) (uint64, error) {
	r.calls++
	if r.calls == 2 {
		if r.fail {
			return 0, errors.New("head RPC offline")
		}
		if r.rollback {
			return 10, nil
		}
	}
	return r.head, nil
}
func TestBroadcast3868RechecksHeadBeforeFinality(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		rollback, fail, valid bool
	}{
		{"stable", false, false, true}, {"head-rollback", true, false, false}, {"head-rpc-failure", false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "finality.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, raw, sender := signedFixture93(t, 3868)
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('finality-3868',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, "finality-3868", hash, raw, 3868, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if err = s.BeginSignedBroadcast(ctx, "finality-3868", hash); err != nil {
				t.Fatal(err)
			}
			h := &types.Header{Number: big.NewInt(10)}
			rpc := &driftingHead3868{chainReader2703: chainReader2703{receipt: &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: h.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}, header: h, head: 12}, rollback: tc.rollback, fail: tc.fail}
			result, err := s.InspectBroadcastChainEvidence2703(ctx, rpc, 3)
			if tc.valid && (err != nil || !result.FinalitySatisfied) {
				t.Fatalf("stable finality rejected: %+v %v", result, err)
			}
			if !tc.valid && (err == nil || (!strings.Contains(err.Error(), "head changed") && !strings.Contains(err.Error(), "head RPC offline"))) {
				t.Fatalf("head drift accepted: %+v %v", result, err)
			}
			if rpc.calls != 2 {
				t.Fatalf("expected two head reads, got %d", rpc.calls)
			}
			var count int
			if e := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); e != nil || count != 1 {
				t.Fatalf("barrier changed: %d %v", count, e)
			}
		})
	}
}
