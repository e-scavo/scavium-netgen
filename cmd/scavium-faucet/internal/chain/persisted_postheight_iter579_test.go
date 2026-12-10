package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// postHeight579 simulates a network switch or a reorg that happens while
// BlockNumber is read, after the earlier canonical evidence checks.
type postHeight579 struct {
	*finalHeight573
	switchAfterHeight bool
	reorgAfterHeight  bool
}

func (c *postHeight579) ChainID(ctx context.Context) (*big.Int, error) {
	if c.switchAfterHeight && c.reads >= 3 {
		return big.NewInt(1), nil
	}
	return c.finalHeight573.ChainID(ctx)
}
func (c *postHeight579) HeaderByNumber(ctx context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(c, &header6565, &err6565)
	if c.reorgAfterHeight && c.reads >= 3 && c.headerReads >= 3 {
		return &types.Header{Number: new(big.Int).Set(n), Extra: []byte("post-height-reorg")}, nil
	}
	return c.finalHeight573.HeaderByNumber(ctx, n)
}
func TestPersisted579PostHeightFence(t *testing.T) {
	for _, tc := range []struct {
		name             string
		switchNet, reorg bool
		want             string
	}{
		{name: "stable"},
		{name: "switch after height", switchNet: true, want: "final payout chain identity"},
		{name: "reorg after height", reorg: true, want: "canonical payout header changed after final height"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base, ref, raw := fixtureFinalHeight573(t)
			base.heights = []uint64{51, 52, 52}
			client := &postHeight579{finalHeight573: base, switchAfterHeight: tc.switchNet, reorgAfterHeight: tc.reorg}
			result, err := InspectPersistedPayout(context.Background(), client, ref, raw, 2)
			if tc.want != "" {
				if err == nil || !strings.Contains(err.Error(), tc.want) || result.Confirmed {
					t.Fatalf("unsafe evidence accepted: %+v %v", result, err)
				}
				return
			}
			if err != nil || !result.Confirmed || result.Confirmations != 3 || client.headerReads != 8 || client.chainReads < 4 {
				t.Fatalf("stable evidence rejected: %+v %v headers=%d chains=%d", result, err, client.headerReads, client.chainReads)
			}
		})
	}
}
