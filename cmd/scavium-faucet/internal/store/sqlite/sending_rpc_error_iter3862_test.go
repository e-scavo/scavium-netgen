package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum"
)

var errRPCIdentity3862 = errors.New("provider identity unavailable 3862")

type failingChainID3862 struct {
	*recoveryRPC235
	calls  int
	failAt int
}

func (r *failingChainID3862) ChainID(context.Context) (*big.Int, error) {
	r.calls++
	if r.calls == r.failAt {
		return nil, errRPCIdentity3862
	}
	return big.NewInt(31337), nil
}

func TestInspect3862PreservesRPCIdentityTransportError(t *testing.T) {
	for _, tc := range []struct {
		name   string
		failAt int
	}{
		{"before-receipt", 1}, {"after-receipt", 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			rpc := &failingChainID3862{recoveryRPC235: &recoveryRPC235{receiptErr: ethereum.NotFound}, failAt: tc.failAt}
			_, err := s.InspectUnresolvedSendingOnChain(context.Background(), rpc, id, 2)
			if !errors.Is(err, errRPCIdentity3862) {
				t.Fatalf("RPC cause lost: %v (calls=%d)", err, rpc.calls)
			}
		})
	}
}
