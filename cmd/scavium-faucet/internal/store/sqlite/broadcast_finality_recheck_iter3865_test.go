package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type driftingBroadcast3865 struct {
	chainReader2703
	reads        int
	driftReceipt bool
	driftHeader  bool
}

func (r *driftingBroadcast3865) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	r.reads++
	if r.driftReceipt && r.reads == 2 {
		copy := *r.receipt
		copy.GasUsed++
		return &copy, nil
	}
	return r.receipt, nil
}
func (r *driftingBroadcast3865) HeaderByNumber(ctx context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(r, &header6565, &err6565)
	if r.driftHeader && r.reads == 2 {
		return &types.Header{Number: new(big.Int).Set(n), Extra: []byte("reorg")}, nil
	}
	return r.header, nil
}
func TestBroadcast3865RechecksFinalityBeforeReporting(t *testing.T) {
	for _, tc := range []struct {
		name            string
		receipt, header bool
		valid           bool
	}{
		{"stable", false, false, true}, {"receipt-drift", true, false, false}, {"header-reorg", false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "finality.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, raw, sender := signedFixture93(t, 3865)
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('finality-3865',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, "finality-3865", hash, raw, 3865, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if err = s.BeginSignedBroadcast(ctx, "finality-3865", hash); err != nil {
				t.Fatal(err)
			}
			h := &types.Header{Number: big.NewInt(10)}
			rpc := &driftingBroadcast3865{chainReader2703: chainReader2703{receipt: &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: h.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}, header: h, head: 12}, driftReceipt: tc.receipt, driftHeader: tc.header}
			result, err := s.InspectBroadcastChainEvidence2703(ctx, rpc, 3)
			if tc.valid && (err != nil || !result.FinalitySatisfied) {
				t.Fatalf("stable finality rejected: %+v %v", result, err)
			}
			if !tc.valid && (err == nil || !strings.Contains(err.Error(), "changed")) {
				t.Fatalf("drift accepted: %+v %v", result, err)
			}
			var count int
			if e := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); e != nil || count != 1 {
				t.Fatalf("barrier changed: %d %v", count, e)
			}
		})
	}
}
