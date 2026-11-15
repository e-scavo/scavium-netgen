package sqlite

import (
	"context"
	"errors"
	"fmt"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// ReconcileConfirmedSignedTransactionsRenewing348 performs a bounded, opt-in
// recovery pass with a lease heartbeat. It never broadcasts or retries payouts.
// A heartbeat failure cancels in-flight RPC and is returned to the operator.
// Every database mutation still independently checks the fencing generation.
func (s *Store) ReconcileConfirmedSignedTransactionsRenewing348(ctx context.Context, client chain.ChainClient, minConfirmations uint64, owner string, ttl time.Duration, maxClaims int) (summary FencedRecoveryBatchSummary, err error) {
	if err = ctx.Err(); err != nil {
		return summary, err
	}
	// Leave enough time for a meaningful heartbeat and avoid timer churn.
	if ttl < 300*time.Millisecond || !validFenceInput(owner, ttl) || nilChainClient328(client) || minConfirmations == 0 || maxClaims <= 0 || maxClaims > 1000 {
		return summary, errors.New("invalid renewing reconciliation input")
	}
	if _, ok := client.(chain.CanonicalHeaderClient); !ok {
		return summary, errors.New("renewing reconciliation requires canonical header RPC")
	}
	token, e := s.AcquireReconciliationFence(ctx, owner, ttl)
	if e != nil {
		return summary, fmt.Errorf("acquire reconciliation fence: %w", e)
	}
	runCtx, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	// Renewal errors are delivered through done; the worker never mutates
	// the token shared with the reconciliation goroutine.
	go func() {
		ticker := time.NewTicker(ttl / 3)
		defer ticker.Stop()
		for {
			select {
			case <-runCtx.Done():
				done <- nil
				return
			case <-ticker.C:
				renewalCtx, cancel := context.WithTimeout(runCtx, ttl/2)
				_, renewErr := s.RenewReconciliationFence(renewalCtx, *token, ttl)
				cancel()
				if renewErr != nil {
					// Iter380: shutdown may cancel a renewal in flight. The
					// completed batch is not a heartbeat failure in that case;
					// genuine lease loss while running remains fatal.
					if runCtx.Err() != nil {
						done <- nil
						return
					}
					stop()
					done <- fmt.Errorf("renew reconciliation fence: %w", renewErr)
					return
				}
			}
		}
	}()
	summary, err = s.ReconcileConfirmedSignedTransactionsFenced(runCtx, client, minConfirmations, *token, maxClaims)
	// Iter381: stop heartbeat and join it before releasing the lease.
	// A renewal must never race a release and silently revive ownership.
	stop()
	heartbeatErr := <-done
	if ctxErr := ctx.Err(); ctxErr != nil {
		err = errors.Join(err, ctxErr)
	}
	// A completed RPC pass does not erase a heartbeat failure that happened
	// concurrently with its last database operation.
	if heartbeatErr != nil {
		err = errors.Join(err, heartbeatErr)
	}
	releaseCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	releaseErr := s.ReleaseReconciliationFence(releaseCtx, *token)
	cancel()
	if releaseErr != nil {
		err = errors.Join(err, fmt.Errorf("release reconciliation fence: %w", releaseErr))
	}
	return summary, err
}
