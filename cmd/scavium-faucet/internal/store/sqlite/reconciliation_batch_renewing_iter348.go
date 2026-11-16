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
func (s *Store) ReconcileConfirmedSignedTransactionsRenewing348(ctx context.Context, client chain.ChainClient, minConfirmations uint64, owner string, ttl time.Duration, maxClaims int) (FencedRecoveryBatchSummary, error) {
	return s.reconcileConfirmedSignedTransactionsRenewingWithCheck423(ctx, client, minConfirmations, owner, ttl, maxClaims, nil)
}

// reconcileConfirmedSignedTransactionsRenewingWithCheck423 executes the optional
// final inspection before stopping the heartbeat and releasing the lease.
// It is private to prevent callers from mistaking a preflight for broadcast permission.
func (s *Store) reconcileConfirmedSignedTransactionsRenewingWithCheck423(ctx context.Context, client chain.ChainClient, minConfirmations uint64, owner string, ttl time.Duration, maxClaims int, check func(context.Context) error) (summary FencedRecoveryBatchSummary, err error) {
	// Iter433: an operator may invoke the public API through a nil *Store.
	// Reject it before acquiring a fence or dereferencing database state.
	if s == nil || s.db == nil {
		return summary, errors.New("renewing reconciliation requires sqlite store")
	}
	// Iter451: reject absent contexts before accessing ctx.Err or starting a
	// heartbeat. A malformed operator call must not panic or acquire a lease.
	if ctx == nil {
		return summary, errors.New("renewing reconciliation requires context")
	}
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
	// Iter424: a preflight must validate the complete durable inventory under
	// the acquired fence before allowing reconciliation to mutate any claim.
	// The public 348 API retains its existing behavior.
	if check != nil {
		if inspectErr := s.inspectRecoveryPreflightInventory424(runCtx); inspectErr != nil {
			err = fmt.Errorf("renewing reconciliation initial inspection: %w", inspectErr)
		}
	}
	// Iter426: the initial inventory may require several SQLite reads. Verify
	// ownership again before issuing any canonical RPC observations; a lease
	// that expired during inspection must not start a reconciliation batch.
	if err == nil && check != nil {
		if fenceErr := s.validateReconciliationFenceRead321(runCtx, *token); fenceErr != nil {
			err = fmt.Errorf("renewing reconciliation fence lost during initial inspection: %w", fenceErr)
		}
	}
	if err == nil && runCtx.Err() != nil {
		err = runCtx.Err()
	}
	if err == nil {
		summary, err = s.ReconcileConfirmedSignedTransactionsFenced(runCtx, client, minConfirmations, *token, maxClaims)
	}
	if err == nil && check != nil && runCtx.Err() == nil {
		if checkErr := check(runCtx); checkErr != nil {
			err = fmt.Errorf("renewing reconciliation final inspection: %w", checkErr)
		}
	}
	// The final inspection may involve SQLite contention or cancellation.
	// Do not report a successful preflight if ownership expired during it.
	if err == nil && check != nil {
		if fenceErr := s.validateReconciliationFenceRead321(runCtx, *token); fenceErr != nil {
			err = fmt.Errorf("renewing reconciliation fence lost during final inspection: %w", fenceErr)
		}
	}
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
