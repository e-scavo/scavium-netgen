package chain

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A provider may return stable receipts to the initial inspection and change
// execution metadata only during the later persistent-payout recheck.
type persistedDrift735 struct {
	*inspectionClient
	header *types.Header
	reads  int
	mutate func(*types.Receipt)
	reuse  bool
}

func (c *persistedDrift735) HeaderByNumber(context.Context, *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(c, &header6565, &err6565)
	return c.header, nil
}
func (c *persistedDrift735) TransactionReceipt(ctx context.Context, h common.Hash) (*types.Receipt, error) {
	c.reads++
	if c.reads == 4 && c.mutate != nil {
		if c.reuse {
			c.mutate(c.inspectionClient.receipt)
			return c.inspectionClient.receipt, nil
		}
		r := snapshotReceipt685(c.inspectionClient.receipt)
		c.mutate(r)
		return r, nil
	}
	return c.inspectionClient.TransactionReceipt(ctx, h)
}
func TestPersisted735RejectsPostInspectionReceiptMetadataDrift(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*types.Receipt)
		reuse  bool
	}{
		{"cumulative gas", func(r *types.Receipt) { r.CumulativeGasUsed++ }, false},
		{"transaction index", func(r *types.Receipt) { r.TransactionIndex++ }, false},
		{"receipt type", func(r *types.Receipt) { r.Type = 2 }, false},
		{"effective gas price", func(r *types.Receipt) { r.EffectiveGasPrice = big.NewInt(999) }, false},
		{"log bloom", func(r *types.Receipt) { r.Bloom[0] = 1 }, false},
		{"mutated reused receipt", func(r *types.Receipt) { r.CumulativeGasUsed++ }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ref, raw := persistedFixture(t)
			header := &types.Header{Number: big.NewInt(50)}
			receipt := &types.Receipt{TxHash: common.HexToHash(ref.TxHash), BlockHash: header.Hash(), BlockNumber: big.NewInt(50), Status: types.ReceiptStatusSuccessful, GasUsed: 21000, CumulativeGasUsed: 21000}
			c := &persistedDrift735{inspectionClient: &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 51}, receipt: receipt}, header: header, mutate: tc.mutate, reuse: tc.reuse}
			got, err := InspectPersistedPayout(context.Background(), c, ref, raw, 2)
			if err == nil || got.Confirmed {
				t.Fatalf("receipt drift accepted: %+v err=%v reads=%d", got, err, c.reads)
			}
		})
	}
}
func TestPersisted735StableAdditionalReceiptChecks(t *testing.T) {
	ref, raw := persistedFixture(t)
	header := &types.Header{Number: big.NewInt(50)}
	receipt := &types.Receipt{TxHash: common.HexToHash(ref.TxHash), BlockHash: header.Hash(), BlockNumber: big.NewInt(50), Status: types.ReceiptStatusSuccessful, GasUsed: 21000, CumulativeGasUsed: 21000}
	c := &persistedDrift735{inspectionClient: &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 51}, receipt: receipt}, header: header}
	got, err := InspectPersistedPayout(context.Background(), c, ref, raw, 2)
	if err != nil || !got.Confirmed || c.reads != 6 {
		t.Fatalf("stable evidence rejected: %+v err=%v reads=%d", got, err, c.reads)
	}
}
