package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter5137: a provider can switch networks on the final header RPC or
// reorganize the receipt block after the additional identity check.
type lateFence5137 struct {
	*changingReceipt567
	header             *types.Header
	headers            int
	chains             int
	switchAfterHeader  bool
	reorgAfterIdentity bool
}

func (c *lateFence5137) ChainID(context.Context) (*big.Int, error) {
	c.chains++
	if c.switchAfterHeader && c.chains >= 6 {
		return big.NewInt(1), nil
	}
	return big.NewInt(31337), nil
}
func (c *lateFence5137) HeaderByNumber(_ context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(c, &header6565, &err6565)
	c.headers++
	if c.reorgAfterIdentity && c.headers >= 8 {
		return &types.Header{Number: new(big.Int).Set(n), Extra: []byte("late reorg")}, nil
	}
	return c.header, nil
}
func TestPersisted5137FinalNetworkAndCanonicalFence(t *testing.T) {
	ref, raw := persistedFixture(t)
	header := &types.Header{Number: big.NewInt(50)}
	receipt := &types.Receipt{TxHash: common.HexToHash(ref.TxHash), BlockHash: header.Hash(), BlockNumber: big.NewInt(50), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	for _, tc := range []struct {
		name             string
		switchNet, reorg bool
		want             string
	}{
		{name: "stable"},
		{name: "switch during last header", switchNet: true, want: "post-header payout chain identity"},
		{name: "reorg after last identity", reorg: true, want: "canonical payout header changed after final network identity"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &lateFence5137{changingReceipt567: &changingReceipt567{inspectionClient: &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 51}, receipt: receipt}, second: receipt}, header: header, switchAfterHeader: tc.switchNet, reorgAfterIdentity: tc.reorg}
			got, err := InspectPersistedPayout(context.Background(), c, ref, raw, 2)
			if tc.want != "" {
				if err == nil || !strings.Contains(err.Error(), tc.want) || got.Confirmed {
					t.Fatalf("unsafe evidence: %+v %v", got, err)
				}
				return
			}
			if err != nil || !got.Confirmed || c.headers != 8 || c.chains < 5 {
				t.Fatalf("stable evidence: %+v %v headers=%d chains=%d", got, err, c.headers, c.chains)
			}
		})
	}
}
