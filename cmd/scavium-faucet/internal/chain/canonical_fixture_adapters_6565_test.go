// Test-only adapters give historical Ethereum fixtures an explicit published
// identity. Capturing the preceding header preserves existing call counts and
// fault injection points; production has no generic-hash fallback.
package chain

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

// persisted_final_evidence_iter570_test.go
func (r *finalEvidence570) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// persisted_final_fence_iter5137_test.go
func (r *lateFence5137) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// persisted_final_receipt_iter5145_test.go
func (r *finalReceiptDrift5145) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// persisted_payout_reconciliation_iter227_test.go
func (r *changingCanonical246) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// persisted_postheight_iter579_test.go
func (r *postHeight579) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// persisted_receipt_metadata_iter735_test.go
func (r *persistedDrift735) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// persisted_receipt_recheck_iter567_test.go
func (r *changingReceipt567) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// signed_final_fence_iter5141_test.go
func (r *lateSignedFence5141) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// signed_reconciliation_canonical_iter87_test.go
func (r *canonicalInspectionClient87) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// signed_reconciliation_posthead_iter1456_test.go
func (r *changingPostHeadHeader1456) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// signed_recovery_recheck_iter699_test.go
func (r *recoveryRecheckClient699) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// token_authority_cancellation_iter1117_test.go
func (r *cancelFinalHeader1117) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// token_authority_cancellation_iter1118_test.go
func (r *cancelFinalRoleHeader1118) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// token_authority_canonical_iter1012_test.go
func (r *canonicalDrift1012) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// token_authority_final_reorg_iter1102_test.go
func (r *finalReorg1102) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// token_authority_final_reorg_iter1102_test.go
func (r *finalRoleReorg1102) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// token_authority_role_canonical_iter1013_test.go
func (r *roleCanonicalDrift1013) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// token_authority_test.go
func (r authorityMock) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return fixturePublishedBlock6565(r.HeaderByNumber(ctx, n))
}

// watcher_ownership_rpc_iter2087_test.go
func (r *stagedOwnershipRPC2087) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// watcher_read_failover_6388_test.go
func (r *readNode6388) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// watcher_rpc_cancellation_iter672_test.go
func (r *cancelWatcherRPC672) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// watcher_rpc_failstop_iter669_test.go
func (r *recheckFailure669) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// watcher_rpc_malformed_iter675_test.go
func (r *malformedRPC675) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// watcher_test.go
func (r *fakeChainForWatcher) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}
