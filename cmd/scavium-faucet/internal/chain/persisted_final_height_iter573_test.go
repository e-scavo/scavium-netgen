package chain

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type finalHeight573 struct {
	*finalEvidence570
	heights   []uint64
	heightErr error
	cancel    context.CancelFunc
	reads     int
}

func (c *finalHeight573) BlockNumber(ctx context.Context) (uint64, error) {
	c.reads++
	if c.reads == 2 {
		if c.cancel != nil {
			c.cancel()
		}
		if c.heightErr != nil {
			return 0, c.heightErr
		}
	}
	if c.reads <= len(c.heights) {
		return c.heights[c.reads-1], nil
	}
	return c.finalEvidence570.BlockNumber(ctx)
}
func fixtureFinalHeight573(t *testing.T) (*finalHeight573, PersistedPayoutIdentity, []byte) {
	t.Helper()
	ref, raw := persistedFixture(t)
	header := &types.Header{Number: big.NewInt(50)}
	receipt := &types.Receipt{TxHash: common.HexToHash(ref.TxHash), BlockHash: header.Hash(), BlockNumber: big.NewInt(50), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	base := &finalEvidence570{changingReceipt567: &changingReceipt567{inspectionClient: &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 51}, receipt: receipt}, header: header, second: receipt}}
	return &finalHeight573{finalEvidence570: base}, ref, raw
}
func TestPersisted571FinalHeightEvidence(t *testing.T) {
	for _, tc := range []struct {
		name          string
		heights       []uint64
		fail          bool
		confirmations uint64
	}{
		{"stable", []uint64{51, 51, 51}, false, 2},
		{"advanced", []uint64{51, 52, 52}, false, 3},
		{"tip regressed", []uint64{51, 51, 50}, true, 0},
		{"tip below receipt", []uint64{51, 51, 49}, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, ref, raw := fixtureFinalHeight573(t)
			c.heights = tc.heights
			out, err := InspectPersistedPayout(context.Background(), c, ref, raw, 2)
			if tc.fail {
				if err == nil || out.Confirmed {
					t.Fatalf("unsafe height accepted: %+v %v", out, err)
				}
				return
			}
			if err != nil || !out.Confirmed || out.Confirmations != tc.confirmations || c.reads != 3 {
				t.Fatalf("incorrect final height: %+v %v reads=%d", out, err, c.reads)
			}
		})
	}
}
func TestPersisted572FinalHeightErrorAndCancellation(t *testing.T) {
	c, ref, raw := fixtureFinalHeight573(t)
	c.heights = []uint64{51, 51}
	c.heightErr = errors.New("rpc tip unavailable")
	out, err := InspectPersistedPayout(context.Background(), c, ref, raw, 2)
	if err == nil || !strings.Contains(err.Error(), "recheck durable confirmation height") || out.Confirmed {
		t.Fatalf("RPC error accepted: %+v %v", out, err)
	}
	c, ref, raw = fixtureFinalHeight573(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c.heights = []uint64{51, 51, 51}
	c.cancel = cancel
	out, err = InspectPersistedPayout(ctx, c, ref, raw, 2)
	if !errors.Is(err, context.Canceled) || out.Confirmed {
		t.Fatalf("late cancelled height accepted: %+v %v", out, err)
	}
}
