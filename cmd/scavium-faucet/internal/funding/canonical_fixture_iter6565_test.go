package funding

import (
	"context"
	"math/big"

	"scavium-netgen/cmd/scavium-faucet/internal/canonicalrpc"
)

// Historical Ethereum fixtures explicitly publish their synthetic identity.
// Production never computes a fallback identity from a generic header.
func (f *chainEvidenceFixture6562) CanonicalRPCBlockByNumber6488_18(_ context.Context, _ *big.Int) (canonicalrpc.Block, error) {
	if f.header == nil {
		return canonicalrpc.Block{}, canonicalrpc.ErrUnavailable
	}
	return canonicalrpc.Block{Hash: f.header.Hash(), Header: f.header}, nil
}
