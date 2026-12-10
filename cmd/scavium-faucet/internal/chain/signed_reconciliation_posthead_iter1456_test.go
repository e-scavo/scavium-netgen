package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

type changingPostHeadHeader1456 struct {
	inspectionClient
	stable, changed *types.Header
	reads           int
	failLast        bool
}

func (c *changingPostHeadHeader1456) HeaderByNumber(_ context.Context, _ *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(c, &header6565, &err6565)
	c.reads++
	if c.reads == 3 {
		if c.failLast {
			return nil, errors.New("header RPC outage")
		}
		return c.changed, nil
	}
	return c.stable, nil
}
func TestInspect1456RejectsReorgAfterFinalHead(t *testing.T) {
	signed, hash := inspectionSigned(t)
	stable := &types.Header{Number: big.NewInt(100)}
	changed := &types.Header{Number: big.NewInt(100), Extra: []byte("reorganized")}
	for _, tc := range []struct {
		name    string
		changed *types.Header
		fail    bool
	}{
		{"reorg", changed, false}, {"missing", nil, false}, {"rpc-error", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &changingPostHeadHeader1456{inspectionClient: inspectionClient{
				fakeClient: fakeClient{chainID: 31337, blockNumber: 103},
				receipt:    &types.Receipt{TxHash: hash, BlockHash: stable.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful},
			}, stable: stable, changed: tc.changed, failLast: tc.fail}
			out, err := InspectSignedAttempt(context.Background(), c, 31337, hash, signed, 2)
			if err == nil || out.Confirmed || out.Reverted || c.reads != 3 {
				t.Fatalf("late reorg certified: out=%+v err=%v headers=%d", out, err, c.reads)
			}
		})
	}
}
func TestInspect1457AcceptsStableHeaderAfterFinalHead(t *testing.T) {
	signed, hash := inspectionSigned(t)
	stable := &types.Header{Number: big.NewInt(100)}
	c := &changingPostHeadHeader1456{inspectionClient: inspectionClient{
		fakeClient: fakeClient{chainID: 31337, blockNumber: 103},
		receipt:    &types.Receipt{TxHash: hash, BlockHash: stable.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful},
	}, stable: stable, changed: stable}
	out, err := InspectSignedAttempt(context.Background(), c, 31337, hash, signed, 2)
	if err != nil || !out.Confirmed || out.Confirmations != 4 || c.reads != 4 {
		t.Fatalf("stable canonical receipt rejected: out=%+v err=%v headers=%d", out, err, c.reads)
	}
}
