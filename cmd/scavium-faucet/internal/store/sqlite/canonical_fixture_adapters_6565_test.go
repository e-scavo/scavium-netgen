// Test-only adapters give historical Ethereum fixtures an explicit published
// identity. Capturing the preceding header preserves existing call counts and
// fault injection points; production has no generic-hash fallback.
package sqlite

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

// authority_activation_test.go
func (r activationRPC) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return fixturePublishedBlock6565(r.HeaderByNumber(ctx, n))
}

// authority_commit_rpc_iter4963_test.go
func (r *rpcHeaderDrift4965) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// broadcast_chain_evidence_iter2703_test.go
func (r chainReader2703) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return fixturePublishedBlock6565(r.HeaderByNumber(ctx, n))
}

// broadcast_fenced_takeover_iter3256_test.go
func (r *takeoverReceiptRPC3256) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// broadcast_finality_recheck_iter3865_test.go
func (r *driftingBroadcast3865) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// broadcast_release_postdelete_canonical_iter3880_test.go
func (r *postDeleteCanonical3880) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// broadcast_reorg_identity_iter2738_test.go
func (r *movingCanonical2739) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// confirmed_canonical_audit_iter2937_test.go
func (r auditRPC2937) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return fixturePublishedBlock6565(r.HeaderByNumber(ctx, n))
}

// confirmed_canonical_cancel_iter2972_test.go
func (r cancelCanonicalRPC2972) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return fixturePublishedBlock6565(r.HeaderByNumber(ctx, n))
}

// confirmed_canonical_header_iter3010_test.go
func (r inconsistentHeaderRPC3010) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return fixturePublishedBlock6565(r.HeaderByNumber(ctx, n))
}

// confirmed_canonical_identity_iter3016_test.go
func (r contradictoryRPC3017) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return fixturePublishedBlock6565(r.HeaderByNumber(ctx, n))
}

// confirmed_canonical_malformed_iter3005_test.go
func (r malformedReceiptRPC3005) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return fixturePublishedBlock6565(r.HeaderByNumber(ctx, n))
}

// confirmed_canonical_snapshot_iter3019_test.go
func (r mutateProofRPC3019) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return fixturePublishedBlock6565(r.HeaderByNumber(ctx, n))
}

// reconciliation_mid_rpc_cancel_iter823_test.go
func (r *canceledCanonicalRPC823) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// reconciliation_post_inspection_cancel_iter824_test.go
func (r *canceledPostInspectionHeader824) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// reconciliation_second_read_fault_iter829_test.go
func (r *secondReadFaultRPC829) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// recovery_rpc_process_crash_iter941_test.go
func (r *crashingRecoveryRPC941) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// sending_rpc_inspection_iter235_test.go
func (r *recoveryRPC235) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return fixturePublishedBlock6565(r.HeaderByNumber(ctx, n))
}

// signed_reconciliation_integration_iter86_test.go
func (r *reconciliationRPC86) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}

// signed_reconciliation_sameheight_iter91_test.go
func (r *sameHeightReorg91) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (canonicalrpc.Block, error) {
	return lastFixtureBlock6565(r, ctx, n, r.HeaderByNumber)
}
