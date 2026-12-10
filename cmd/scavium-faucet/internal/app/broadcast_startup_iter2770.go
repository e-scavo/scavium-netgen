package app

import (
	"context"
	"math/big"

	"scavium-netgen/cmd/scavium-faucet/internal/canonicalrpc"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// strictStartupBroadcastReader2770 combines the mandatory production ChainID
// interface with canonical header lookup. No fallback to the legacy reader is
// permitted when startup is recovering a crashed live RPC transmission.
type strictStartupBroadcastReader2770 struct {
	chain.ChainClient
	chain.CanonicalHeaderClient
}

var _ chain.CanonicalRPCBlockReader6488_18 = strictStartupBroadcastReader2770{}

// Embedding the narrow interfaces alone hides the concrete client's published
// capability. Forward it explicitly and refuse startup recovery if absent.
func (r strictStartupBroadcastReader2770) CanonicalRPCBlockByNumber6488_18(ctx context.Context, number *big.Int) (chain.CanonicalRPCBlock6488_18, error) {
	published, ok := r.ChainClient.(chain.CanonicalRPCBlockReader6488_18)
	if !ok {
		return chain.CanonicalRPCBlock6488_18{}, canonicalrpc.ErrUnavailable
	}
	return published.CanonicalRPCBlockByNumber6488_18(ctx, number)
}
