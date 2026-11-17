package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// ReconcileConfirmedSignedTransactionsOnce345 is an explicitly invoked,
// single-pass operator entry point. It owns the lease lifecycle and does not
// enable worker retries, broadcasting, nonce release, or requeueing.
// A lost or expired lease is never released using a replacement token.
func (s *Store) ReconcileConfirmedSignedTransactionsOnce345(ctx context.Context, client chain.ChainClient, minConfirmations uint64, owner string, ttl time.Duration, maxClaims int) (summary FencedRecoveryBatchSummary, err error) {
	// Iter752: validate the operator boundary before touching the context
	// or acquiring a durable reconciliation lease.
	if s == nil || s.db == nil {
		return summary, errors.New("one-shot reconciliation requires sqlite store")
	}
	if ctx == nil {
		return summary, errors.New("one-shot reconciliation requires context")
	}
	if err = ctx.Err(); err != nil {
		return summary, err
	}
	if nilChainClient328(client) || minConfirmations == 0 || minConfirmations > math.MaxInt64 || maxClaims <= 0 || maxClaims > 1000 || !validFenceInput(owner, ttl) {
		return summary, errors.New("invalid one-shot fenced reconciliation input")
	}
	if canonical, ok := client.(chain.CanonicalHeaderClient); !ok || nilReconciliationClient806(canonical) {
		return summary, errors.New("one-shot reconciliation requires canonical header RPC")
	}
	token, acquireErr := s.AcquireReconciliationFence(ctx, owner, ttl)
	if acquireErr != nil {
		return summary, fmt.Errorf("acquire reconciliation fence: %w", acquireErr)
	}
	defer func() {
		// A cancelled RPC context must not prevent lease cleanup. A bounded
		// independent context is used only to release this exact token.
		releaseCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		releaseErr := retryBusyFenceOperation791(releaseCtx, func() error {
			return s.ReleaseReconciliationFence(releaseCtx, *token)
		})
		if releaseErr != nil {
			err = errors.Join(err, fmt.Errorf("release reconciliation fence: %w", releaseErr))
		}
	}()
	return s.ReconcileConfirmedSignedTransactionsFenced(ctx, client, minConfirmations, *token, maxClaims)
}
