package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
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
	if ttl < 300*time.Millisecond || !validFenceInput(owner, ttl) || nilChainClient328(client) || minConfirmations == 0 || minConfirmations > math.MaxInt64 || maxClaims <= 0 || maxClaims > 1000 {
		return summary, errors.New("invalid renewing reconciliation input")
	}
	if canonical, ok := client.(chain.CanonicalHeaderClient); !ok || nilReconciliationClient806(canonical) {
		return summary, errors.New("renewing reconciliation requires canonical header RPC")
	}
	// Iter6488.15: SQLite writers can hold BEGIN IMMEDIATE for longer than
	// the generic 25-attempt fence budget. Only the preflight acquisition
	// gets a bounded extended BUSY window; authority checks do not change.
	token, e := s.acquireReconciliationFenceBounded6488_15(ctx, owner, ttl)
	if e != nil {
		return summary, fmt.Errorf("acquire reconciliation fence: %w", e)
	}
	// Iter2169: the heartbeat must publish its renewed expiration. Since
	// Iter2167 a token's own expiry is an authority boundary: retaining the
	// original token causes a healthy multi-TTL recovery to lose its lease.
	// Protect both reads and renewal publication against concurrent RPC work.
	var tokenMu sync.RWMutex
	// Iter2525: retain a continuity witness independent of the batch's
	// observation cadence. Each successful SQLite renewal must have completed
	// before the preceding published expiry; a late renewal cannot repair a
	// gap. The witness is irrevocably invalidated on heartbeat failure.
	continuous := true
	currentToken := func() ReconciliationFence {
		tokenMu.RLock()
		defer tokenMu.RUnlock()
		return *token
	}
	runCtx, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	// Renewal errors are delivered through done; the worker publishes the
	// refreshed token under the mutex for every subsequent fence check.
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
				// Iter1858: renewal already retries BUSY with fresh transactions.
				// A second outer retry can multiply attempts and obscure latency.
				renewed, renewErr := s.RenewReconciliationFence(renewalCtx, currentToken(), ttl)
				cancel()
				if renewErr == nil {
					tokenMu.Lock()
					// Iter2542: a successful SQLite renewal is not proof of
					// uninterrupted authority. If the previous publication
					// expired before this renewal completed, or its identity
					// changed, immediately cancel the in-flight RPC rather
					// than waiting for the next batch fence observation.
					if !publishRenewedCleanupToken2551(token, renewed, time.Now()) {
						continuous = false
					}
					stillContinuous := continuous
					tokenMu.Unlock()
					if !stillContinuous {
						stop()
						done <- errors.New("renew reconciliation fence: uninterrupted lease authority lost")
						return
					}
				}
				if renewErr != nil {
					tokenMu.Lock()
					continuous = false
					tokenMu.Unlock()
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
	// Iter1418: the public renewing operator must not bypass the durable
	// inventory preflight merely because it has no optional final callback.
	// Resolved historical nonce collisions are outside the bounded pending
	// batch and must still block every operator recovery mode.
	if inspectErr := s.inspectRecoveryPreflightInventory424(runCtx); inspectErr != nil {
		err = fmt.Errorf("renewing reconciliation initial inspection: %w", inspectErr)
	}
	// Iter426: the initial inventory may require several SQLite reads. Verify
	// ownership again before issuing any canonical RPC observations; a lease
	// that expired during inspection must not start a reconciliation batch.
	if err == nil {
		if fenceErr := s.validateReconciliationFenceRead321(runCtx, currentToken()); fenceErr != nil {
			err = fmt.Errorf("renewing reconciliation fence lost during initial inspection: %w", fenceErr)
		}
	}
	if err == nil && runCtx.Err() != nil {
		err = runCtx.Err()
	}
	if err == nil {
		continuityProof := func() bool {
			tokenMu.RLock()
			defer tokenMu.RUnlock()
			return continuous && token.ExpiresAt.After(time.Now()) && runCtx.Err() == nil
		}
		summary, err = s.reconcileConfirmedSignedTransactionsWithToken2169(runCtx, client, minConfirmations, currentToken, maxClaims, continuityProof)
	}
	// Iter1427: verify the heartbeat still owns this generation before the
	// potentially lengthy postflight scan. A stale operator must not spend
	// additional time inspecting history under a lease it no longer owns.
	if err == nil {
		if fenceErr := s.validateReconciliationFenceRead321(runCtx, currentToken()); fenceErr != nil {
			err = fmt.Errorf("renewing reconciliation lease lost before postflight: %w", fenceErr)
		}
	}
	// Iter1420: always re-inspect the persisted inventory after the bounded
	// batch, even for direct public API callers without an optional callback.
	// The heartbeat continues during this read and the fence is checked again.
	if err == nil {
		if postErr := s.inspectRecoveryPreflightInventory424(runCtx); postErr != nil {
			err = fmt.Errorf("renewing reconciliation inventory postflight: %w", postErr)
		}
	}
	if err == nil {
		if fenceErr := s.validateReconciliationFenceRead321(runCtx, currentToken()); fenceErr != nil {
			err = fmt.Errorf("renewing reconciliation lease lost after postflight: %w", fenceErr)
		}
	}
	// Iter1423: a cancelled heartbeat context must not silently skip the
	// mandatory final callback and turn the pass into a success.
	if err == nil && runCtx.Err() != nil {
		err = runCtx.Err()
	}
	if err == nil && check != nil {
		if checkErr := check(runCtx); checkErr != nil {
			err = fmt.Errorf("renewing reconciliation final inspection: %w", checkErr)
		}
	}
	// The final inspection may involve SQLite contention or cancellation.
	// Do not report a successful preflight if ownership expired during it.
	if err == nil && check != nil {
		if fenceErr := s.validateReconciliationFenceRead321(runCtx, currentToken()); fenceErr != nil {
			err = fmt.Errorf("renewing reconciliation fence lost during final inspection: %w", fenceErr)
		}
	}
	// Iter1424: the optional final callback is allowed to run arbitrary
	// read-only checks, but a concurrent SQLite writer can change durable
	// history while that callback runs. Re-inspect the complete inventory
	// after it returns; a valid lease alone cannot certify the snapshot.
	if err == nil && check != nil {
		if postErr := s.inspectRecoveryPreflightInventory424(runCtx); postErr != nil {
			err = fmt.Errorf("renewing reconciliation inventory changed during final inspection: %w", postErr)
		}
	}
	if err == nil && check != nil {
		if fenceErr := s.validateReconciliationFenceRead321(runCtx, currentToken()); fenceErr != nil {
			err = fmt.Errorf("renewing reconciliation lease lost after final inventory recheck: %w", fenceErr)
		}
	}
	// Iter3439: the last SQLite authority read can complete immediately before
	// the published expiry. Validate the completion boundary while the
	// heartbeat is still active, and reject a broken renewal history even if
	// the last SQL read happened to observe the same lease generation.
	if err == nil {
		tokenMu.RLock()
		continuousAtReturn := continuous
		finalToken := *token
		tokenMu.RUnlock()
		if !continuousAtReturn {
			err = errors.New("renewing reconciliation uninterrupted lease authority lost at completion")
		} else if completionErr := validateFenceReadCompletion2415(runCtx, finalToken, time.Now().UTC()); completionErr != nil {
			err = fmt.Errorf("renewing reconciliation authority lost at completion: %w", completionErr)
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
	// Iter3441: joining the heartbeat is a second completion boundary. The
	// worker may have published a discontinuity or the lease may have expired
	// between the last in-flight check and shutdown. Observe the final token
	// under the same mutex used by renewal publication. Do not use runCtx here:
	// it was intentionally cancelled to stop the heartbeat.
	if err == nil {
		tokenMu.RLock()
		joinedContinuous := continuous
		joinedToken := *token
		tokenMu.RUnlock()
		if !joinedContinuous {
			err = errors.New("renewing reconciliation uninterrupted lease authority lost at heartbeat shutdown")
		} else if completionErr := validateFenceReadCompletion2415(ctx, joinedToken, time.Now().UTC()); completionErr != nil {
			err = fmt.Errorf("renewing reconciliation authority lost at heartbeat shutdown: %w", completionErr)
		}
	}
	// Iter6488.14: do not cap cleanup at the same five seconds used by
	// SQLite busy_timeout. The exact renewed token bounds the new cleanup
	// budget; expiration or successor ownership still fails closed.
	releaseErr := s.releaseReconciliationFenceBounded6488_14(currentToken())
	if releaseErr != nil {
		err = errors.Join(err, fmt.Errorf("release reconciliation fence: %w", releaseErr))
	}
	return summary, err
}

// retryBusyFenceRenewal790 retries only transient SQLite writer contention.
// The heartbeat's existing ttl/2 deadline bounds the entire retry window;
// stale, expired, corrupt, or otherwise failed leases are never retried.
// Each attempt opens a new transaction, avoiding WAL snapshot-upgrade loops.
func retryBusyFenceRenewal790(ctx context.Context, renew func() error) error {
	return retryBusyFenceOperation791(ctx, renew)
}

// retryBusyFenceOperation791 is shared by renewal and cleanup. A hard attempt
// ceiling prevents an unbounded retry loop if a caller accidentally supplies
// a context without a deadline. The caller still controls the tighter timeout.
// Only SQLite BUSY is retryable; a lost/stale fence remains a hard failure.
func retryBusyFenceOperation791(ctx context.Context, operation func() error) error {
	if ctx == nil || operation == nil {
		return errors.New("reconciliation fence retry requires context and operation")
	}
	for attempt := 0; attempt < 25; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := operation()
		// Iter793: a successful callback is not proof that its context
		// remained live through completion. Do not acknowledge a renewal
		// or release after cancellation/deadline, even if the SQLite
		// driver returned success concurrently with cancellation.
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err == nil || !isSQLiteBusyReservation(err) || attempt == 24 {
			return err
		}
		// A short bounded backoff allows the competing writer to finish, but
		// never permits renewal after the caller's deadline or cancellation.
		timer := time.NewTimer(20 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return errors.New("reconciliation fence retry exhausted")
}

// renewalContinuity2547 is deliberately evaluated at the moment a completed
// SQLite renewal is published. A successful SQL update is not permission to
// revive an already expired observation; the heartbeat must fail closed even
// if the database accepted a delayed renewal. The explicit completion time
// makes the boundary deterministic in adversarial tests without sleeps.
func renewalContinuity2547(previous, renewed ReconciliationFence, completedAt time.Time) bool {
	return previous.Owner != "" && previous.Generation > 0 &&
		previous.ExpiresAt.After(completedAt) &&
		renewed.Owner == previous.Owner && renewed.Generation == previous.Generation &&
		renewed.ExpiresAt.After(completedAt) && !renewed.ExpiresAt.Before(previous.ExpiresAt)
}

// publishRenewedCleanupToken2551 updates the cleanup authority only after a
// continuous renewal has been proven. In particular, a late, malformed or
// foreign generation must not replace the token used by the deferred release.
// Caller holds tokenMu; no caller may access current without the same lock.
func publishRenewedCleanupToken2551(current, renewed *ReconciliationFence, completedAt time.Time) bool {
	if current == nil || renewed == nil || !renewalContinuity2547(*current, *renewed, completedAt) {
		return false
	}
	*current = *renewed
	return true
}
