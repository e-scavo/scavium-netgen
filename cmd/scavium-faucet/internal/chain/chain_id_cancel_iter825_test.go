package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"
)

type cancelChainID825 struct {
	inspectionClient
	cancel  context.CancelFunc
	result  *big.Int
	failure error
	calls   int
}

func (c *cancelChainID825) ChainID(context.Context) (*big.Int, error) {
	c.calls++
	c.cancel()
	return c.result, c.failure
}

func TestValidateChainID825CancellationOverridesProviderFailure(t *testing.T) {
	for _, tc := range []struct {
		name    string
		result  *big.Int
		failure error
	}{
		{"transport-error", nil, errors.New("connection reset")},
		{"wrong-network", big.NewInt(1), nil},
		{"matching-network", big.NewInt(31337), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			rpc := &cancelChainID825{cancel: cancel, result: tc.result, failure: tc.failure}
			if err := ValidateChainID(ctx, rpc, 31337); !errors.Is(err, context.Canceled) {
				t.Fatalf("expected cancellation, got %v", err)
			}
			if rpc.calls != 1 {
				t.Fatalf("expected one RPC call, got %d", rpc.calls)
			}
		})
	}
}

func TestValidateChainID825UncancelledProviderErrorPreserved(t *testing.T) {
	rpc := &inspectionClient{fakeClient: fakeClient{chainID: 1}}
	if err := ValidateChainID(context.Background(), rpc, 31337); err == nil || errors.Is(err, context.Canceled) {
		t.Fatalf("unexpected network validation error: %v", err)
	}
}

func TestInspectSignedAttempt825ChainIDCancellationOverridesProviderFailure(t *testing.T) {
	signed, hash := inspectionSigned(t)
	for _, tc := range []struct {
		name    string
		result  *big.Int
		failure error
	}{
		{"transport-error", nil, errors.New("provider unavailable")},
		{"wrong-network", big.NewInt(1), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			rpc := &cancelChainID825{cancel: cancel, result: tc.result, failure: tc.failure}
			observation, err := InspectSignedAttempt(ctx, rpc, 31337, hash, signed, 1)
			if !errors.Is(err, context.Canceled) || observation.ReceiptFound || observation.Confirmed {
				t.Fatalf("cancelled chain ID accepted: %+v, %v", observation, err)
			}
			if rpc.calls != 1 {
				t.Fatalf("unexpected chain ID calls: %d", rpc.calls)
			}
		})
	}
}
