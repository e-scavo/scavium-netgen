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
		// Iter1857: ReleaseReconciliationFence owns the bounded BUSY retry.
		// Avoid nesting two 25-attempt retry loops during cleanup.
		releaseErr := s.ReleaseReconciliationFence(releaseCtx, *token)
		if releaseErr != nil {
			err = errors.Join(err, fmt.Errorf("release reconciliation fence: %w", releaseErr))
		}
	}()
	// Iter1416: the one-shot entry point must apply the same complete durable
	// inventory preflight as the renewing operator. The bounded batch validates
	// unresolved attempts, but a resolved historical nonce collision can exist
	// outside its snapshot. Reject it before issuing any canonical RPC calls.
	if preflightErr := s.inspectRecoveryPreflightInventory424(ctx); preflightErr != nil {
		return summary, fmt.Errorf("one-shot recovery inventory preflight: %w", preflightErr)
	}
	// Iter1417: a long inventory inspection must not authorize a batch under
	// an expired or replaced lease. The fenced batch checks again independently.
	if fenceErr := s.validateReconciliationFenceRead321(ctx, *token); fenceErr != nil {
		return summary, fmt.Errorf("one-shot recovery lease lost after preflight: %w", fenceErr)
	}
	summary, err = s.ReconcileConfirmedSignedTransactionsFenced(ctx, client, minConfirmations, *token, maxClaims)
	if err != nil {
		return summary, err
	}
	// Iter1426: a slow canonical RPC pass can outlive the one-shot lease.
	// Reject lost ownership before starting the potentially expensive postflight
	// inventory scan; the scan is not authorization to renew an expired lease.
	if fenceErr := s.validateReconciliationFenceRead321(ctx, *token); fenceErr != nil {
		return summary, fmt.Errorf("one-shot recovery lease lost before postflight: %w", fenceErr)
	}
	// Iter1419: inspect the durable inventory after the bounded batch, while
	// the same fence remains owned. A successful batch alone does not certify
	// unrelated historical evidence or concurrently changed reservations.
	if postErr := s.inspectRecoveryPreflightInventory424(ctx); postErr != nil {
		return summary, fmt.Errorf("one-shot recovery inventory postflight: %w", postErr)
	}
	if fenceErr := s.validateReconciliationFenceRead321(ctx, *token); fenceErr != nil {
		return summary, fmt.Errorf("one-shot recovery lease lost after postflight: %w", fenceErr)
	}
	// Iter1422: a cancellation racing the final read must never be
	// acknowledged as a successful operator recovery.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return summary, ctxErr
	}
	// Iter3438: a final SQLite lease read may finish immediately before the
	// one-shot deadline. Reject success if authority has expired by the time
	// the operator returns; this never grants permission to retry a payout.
	if completionErr := validateFenceReadCompletion2415(ctx, *token, time.Now().UTC()); completionErr != nil {
		return summary, fmt.Errorf("one-shot recovery authority lost at completion: %w", completionErr)
	}
	return summary, nil
}
