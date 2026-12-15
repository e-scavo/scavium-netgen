package chain

import (
	"context"
	"math/big"

	"scavium-netgen/cmd/scavium-faucet/internal/canonicalrpc"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Historical aliases preserve the existing chain API. The common read-only
// contract also serves financial verification without a chain/funding cycle.
type CanonicalRPCBlock6488_18 = canonicalrpc.Block
type CanonicalRPCBlockReader6488_18 = canonicalrpc.Reader

// CanonicalRPCBlockByNumber6488_18 obtains identity and header from the SAME
// eth_getBlockByNumber response. Missing published identity always fails closed.
func (c *Client) CanonicalRPCBlockByNumber6488_18(ctx context.Context, number *big.Int) (CanonicalRPCBlock6488_18, error) {
	defer observability.ObserveLifecycleRPC6572(ctx)()
	if c == nil || c.ec == nil {
		return CanonicalRPCBlock6488_18{}, canonicalrpc.ErrUnavailable
	}
	return canonicalrpc.ReadBlock(ctx, c.ec.Client(), number)
}

// PublishedCanonicalHeaderHash6488_18 requires published identity, including
// for adapters and test doubles. No generic Ethereum hash fallback is allowed.
func PublishedCanonicalHeaderHash6488_18(ctx context.Context, reader CanonicalHeaderClient, header *types.Header) (common.Hash, error) {
	published, ok := reader.(CanonicalRPCBlockReader6488_18)
	if !ok {
		return common.Hash{}, canonicalrpc.ErrUnavailable
	}
	return canonicalrpc.PublishedHeaderHash(ctx, published, header)
}

func MatchCanonicalHeader6488_18(ctx context.Context, reader CanonicalHeaderClient, header *types.Header, height *big.Int, receiptHash common.Hash) (bool, error) {
	published, ok := reader.(CanonicalRPCBlockReader6488_18)
	if !ok {
		return false, canonicalrpc.ErrUnavailable
	}
	return canonicalrpc.MatchHeader(ctx, published, header, height, receiptHash)
}

// Any uncertainty prevents durable payment resolution in recovery callers.
func canonicalMatched6488_18(ctx context.Context, reader CanonicalHeaderClient, header *types.Header, height *big.Int, expected common.Hash) bool {
	match, err := MatchCanonicalHeader6488_18(ctx, reader, header, height, expected)
	return err == nil && match && ctx != nil && ctx.Err() == nil
}
