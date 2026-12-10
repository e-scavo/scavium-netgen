package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter5145: a late receipt mutation after the last canonical header must not
// resolve a durable payout, even if the previous four reads were consistent.
type finalReceiptDrift5145 struct {
	*inspectionClient
	header *types.Header
	reads  int
	drift  string
}

func (c *finalReceiptDrift5145) HeaderByNumber(context.Context, *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(c, &header6565, &err6565)
	return c.header, nil
}
func (c *finalReceiptDrift5145) TransactionReceipt(ctx context.Context, h common.Hash) (*types.Receipt, error) {
	c.reads++
	if c.reads == 6 {
		if c.drift == "missing" {
			return nil, ethereum.NotFound
		}
		if c.drift == "logs" {
			r := snapshotReceipt685(c.inspectionClient.receipt)
			r.CumulativeGasUsed++
			return r, nil
		}
		if c.drift == "block" {
			r := snapshotReceipt685(c.inspectionClient.receipt)
			r.BlockHash = common.HexToHash("0x1234")
			return r, nil
		}
	}
	return c.inspectionClient.TransactionReceipt(ctx, h)
}
func TestPersisted5145FinalReceiptFence(t *testing.T) {
	for _, drift := range []string{"stable", "missing", "logs", "block"} {
		t.Run(drift, func(t *testing.T) {
			ref, raw := persistedFixture(t)
			header := &types.Header{Number: big.NewInt(50)}
			receipt := &types.Receipt{TxHash: common.HexToHash(ref.TxHash), BlockHash: header.Hash(), BlockNumber: big.NewInt(50), Status: types.ReceiptStatusSuccessful, GasUsed: 21000, CumulativeGasUsed: 21000}
			c := &finalReceiptDrift5145{inspectionClient: &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 51}, receipt: receipt}, header: header, drift: drift}
			out, err := InspectPersistedPayout(context.Background(), c, ref, raw, 2)
			if drift == "stable" {
				if err != nil || !out.Confirmed || c.reads != 6 {
					t.Fatalf("stable: %+v %v reads=%d", out, err, c.reads)
				}
				return
			}
			if err == nil || out.Confirmed || !strings.Contains(err.Error(), "final payout") {
				t.Fatalf("late drift accepted: %+v %v", out, err)
			}
		})
	}
}
