package httpapi

import (
	"context"
	"math/big"

	"scavium-netgen/cmd/scavium-faucet/internal/canonicalrpc"
)

// Only deterministic test RPCs may compute their synthetic published hashes.
func (f *fundingRPCFake6562) CanonicalRPCBlockByNumber6488_18(_ context.Context, _ *big.Int) (canonicalrpc.Block, error) {
	if f.header == nil {
		return canonicalrpc.Block{}, canonicalrpc.ErrUnavailable
	}
	return canonicalrpc.Block{Hash: f.header.Hash(), Header: f.header}, nil
}

func (f httpAuthorityRPC) CanonicalRPCBlockByNumber6488_18(ctx context.Context, number *big.Int) (canonicalrpc.Block, error) {
	header, err := f.HeaderByNumber(ctx, number)
	if err != nil {
		return canonicalrpc.Block{}, err
	}
	if header == nil {
		return canonicalrpc.Block{}, canonicalrpc.ErrUnavailable
	}
	return canonicalrpc.Block{Hash: header.Hash(), Header: header}, nil
}
