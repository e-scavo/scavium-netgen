package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter5141: direct signed-attempt inspection (not only the persisted-payout
// wrapper) must fail closed if a provider switches networks on the final
// canonical-header RPC, or reorganizes during the subsequent identity query.
type lateSignedFence5141 struct {
	*recoveryRecheckClient699
	chains             int
	headers            int
	switchAfterHeader  bool
	reorgAfterIdentity bool
}

func (c *lateSignedFence5141) ChainID(ctx context.Context) (*big.Int, error) {
	c.chains++
	if c.switchAfterHeader && c.chains >= 3 {
		return big.NewInt(1), nil
	}
	return big.NewInt(31337), nil
}
func (c *lateSignedFence5141) HeaderByNumber(ctx context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(c, &header6565, &err6565)
	c.headers++
	if c.reorgAfterIdentity && c.headers == 4 {
		return &types.Header{Number: new(big.Int).Set(n), Extra: []byte("late reorg")}, nil
	}
	return c.recoveryRecheckClient699.HeaderByNumber(ctx, n)
}
func TestSigned5141FinalNetworkAndCanonicalFence(t *testing.T) {
	for _, tc := range []struct {
		name             string
		switchNet, reorg bool
		want             string
	}{
		{name: "stable"},
		{name: "network changed on last header", switchNet: true, want: "post-header durable recovery network"},
		{name: "reorg during last identity", reorg: true, want: "durable canonical header changed after final network identity"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base, raw, hash := recoveryClient699(t)
			c := &lateSignedFence5141{recoveryRecheckClient699: base, switchAfterHeader: tc.switchNet, reorgAfterIdentity: tc.reorg}
			out, err := InspectSignedAttempt(context.Background(), c, 31337, hash, raw, 2)
			if tc.want != "" {
				if err == nil || !strings.Contains(err.Error(), tc.want) || out.Confirmed || out.Reverted {
					t.Fatalf("unsafe evidence: %+v %v", out, err)
				}
				return
			}
			if err != nil || !out.Confirmed || c.headers != 4 || c.chains < 3 {
				t.Fatalf("stable evidence: %+v %v headers=%d chains=%d", out, err, c.headers, c.chains)
			}
		})
	}
}
