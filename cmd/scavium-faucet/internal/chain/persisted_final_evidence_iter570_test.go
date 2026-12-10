package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type finalEvidence570 struct {
	*changingReceipt567
	headerReads   int
	chainReads    int
	reorgOnFinal  bool
	switchNetwork bool
}

func (c *finalEvidence570) HeaderByNumber(ctx context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(c, &header6565, &err6565)
	c.headerReads++
	if c.reorgOnFinal && c.headerReads == 3 {
		return &types.Header{Number: big.NewInt(50), Extra: []byte("reorg")}, nil
	}
	return c.changingReceipt567.HeaderByNumber(ctx, n)
}
func (c *finalEvidence570) ChainID(ctx context.Context) (*big.Int, error) {
	c.chainReads++
	if c.switchNetwork && c.chainReads >= 2 {
		return big.NewInt(1), nil
	}
	return big.NewInt(31337), nil
}
func TestPersisted570FinalEvidenceFence(t *testing.T) {
	ref, raw := persistedFixture(t)
	header := &types.Header{Number: big.NewInt(50)}
	receipt := &types.Receipt{TxHash: common.HexToHash(ref.TxHash), BlockHash: header.Hash(), BlockNumber: big.NewInt(50), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	for _, tc := range []struct {
		name    string
		reorg   bool
		network bool
		gas     bool
		fail    bool
	}{
		{name: "stable"}, {name: "gas changed", gas: true, fail: true}, {name: "network changed", network: true, fail: true}, {name: "reorg after receipt", reorg: true, fail: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			second := *receipt
			if tc.gas {
				second.GasUsed++
			}
			c := &finalEvidence570{changingReceipt567: &changingReceipt567{inspectionClient: &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 51}, receipt: receipt}, header: header, second: &second}, reorgOnFinal: tc.reorg, switchNetwork: tc.network}
			out, err := InspectPersistedPayout(context.Background(), c, ref, raw, 2)
			if tc.fail {
				if err == nil || out.Confirmed {
					t.Fatalf("unsafe evidence accepted: %+v %v", out, err)
				}
				return
			}
			if err != nil || !out.Confirmed || c.headerReads != 8 || c.chainReads < 3 {
				t.Fatalf("stable evidence rejected: %+v %v headers=%d chain=%d", out, err, c.headerReads, c.chainReads)
			}
		})
	}
}
func TestPersisted570ChangedGasExplicit(t *testing.T) {
	ref, raw := persistedFixture(t)
	header := &types.Header{Number: big.NewInt(50)}
	receipt := &types.Receipt{TxHash: common.HexToHash(ref.TxHash), BlockHash: header.Hash(), BlockNumber: big.NewInt(50), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	second := *receipt
	second.GasUsed = 22000
	c := &finalEvidence570{changingReceipt567: &changingReceipt567{inspectionClient: &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 51}, receipt: receipt}, header: header, second: &second}}
	_, err := InspectPersistedPayout(context.Background(), c, ref, raw, 2)
	if err == nil || !strings.Contains(err.Error(), "receipt changed") {
		t.Fatalf("unexpected error: %v", err)
	}
}
