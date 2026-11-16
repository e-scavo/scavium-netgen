package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"
)

type typedNilChain558 struct{ ChainClient }

func (*typedNilChain558) ChainID(context.Context) (*big.Int, error) { panic("typed nil RPC invoked") }

type cancellationChain558 struct {
	ChainClient
	cancel context.CancelFunc
}

func (c cancellationChain558) ChainID(context.Context) (*big.Int, error) {
	c.cancel()
	return big.NewInt(31337), nil
}

func TestChain556RejectsMissingDependenciesBeforeRPC(t *testing.T) {
	var nilClient ChainClient = (*typedNilChain558)(nil)
	for _, tc := range []struct {
		name   string
		ctx    context.Context
		client ChainClient
		id     int64
	}{
		{"nil context", nil, nilClient, 31337},
		{"nil client", context.Background(), nil, 31337},
		{"typed nil client", context.Background(), nilClient, 31337},
		{"zero chain", context.Background(), nilClient, 0},
		{"negative chain", context.Background(), nilClient, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateChainID(tc.ctx, tc.client, tc.id); err == nil {
				t.Fatal("expected fail-closed error")
			}
		})
	}
}

func TestChain557CancelledRPCResponseCannotAuthorize(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	err := ValidateChainID(ctx, cancellationChain558{cancel: cancel}, 31337)
	if err != context.Canceled {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestChain558ValidAndWrongNetwork(t *testing.T) {
	client := &fakeClient{chainID: 31337}
	if err := ValidateChainID(context.Background(), client, 31337); err != nil {
		t.Fatal(err)
	}
	if err := ValidateChainID(context.Background(), client, 1); err == nil || !strings.Contains(err.Error(), "mismatch") {
		t.Fatalf("wrong network accepted: %v", err)
	}
}
