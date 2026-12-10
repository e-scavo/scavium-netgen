// Test-only adapters give historical Ethereum fixtures an explicit published
// identity. Capturing the preceding header preserves existing call counts and
// fault injection points; production has no generic-hash fallback.
package app

import (
	"context"
	"errors"
	"math/big"
	"sync"

	"scavium-netgen/cmd/scavium-faucet/internal/canonicalrpc"

	"github.com/ethereum/go-ethereum/core/types"
)

type canonicalFixture6565 struct {
	header *types.Header
	err    error
}

var canonicalFixtures6565 sync.Map

func rememberCanonicalFixture6565(receiver interface{}, header **types.Header, err *error) {
	var copyHeader *types.Header
	if *header != nil {
		copyHeader = types.CopyHeader(*header)
		if (*header).Number == nil {
			copyHeader.Number = nil
		}
		if (*header).Difficulty == nil {
			copyHeader.Difficulty = nil
		}
	}
	canonicalFixtures6565.Store(receiver, canonicalFixture6565{copyHeader, *err})
}

func fixturePublishedBlock6565(header *types.Header, err error) (canonicalrpc.Block, error) {
	if err != nil {
		return canonicalrpc.Block{}, err
	}
	if header == nil || header.Number == nil {
		return canonicalrpc.Block{}, errors.New("invalid test header")
	}
	return canonicalrpc.Block{Hash: header.Hash(), Header: header}, nil
}

func lastFixtureBlock6565(receiver interface{}, ctx context.Context, height *big.Int, read func(context.Context, *big.Int) (*types.Header, error)) (canonicalrpc.Block, error) {
	if snapshot, ok := canonicalFixtures6565.Load(receiver); ok {
		v := snapshot.(canonicalFixture6565)
		if v.err != nil {
			return canonicalrpc.Block{}, v.err
		}
		if v.header != nil && v.header.Number != nil && height != nil && v.header.Number.Cmp(height) == 0 {
			return fixturePublishedBlock6565(v.header, nil)
		}
	}
	return fixturePublishedBlock6565(read(ctx, height))
}

// live_recovery_wiring_iter474_test.go
func (r emptyCanonicalRPC474) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return fixturePublishedBlock6565(r.HeaderByNumber(ctx, n))
}

// live_worker_detached_acceptance_6460_test.go
func (r *detachedWorkerRPC6460) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// live_worker_sigkill_iter2790_test.go
func (r *recoveryRPC2790) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// worker_audit_fallback_6400_test.go
func (r auditPrimary6400) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return fixturePublishedBlock6565(r.HeaderByNumber(ctx, n))
}
