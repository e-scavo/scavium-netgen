package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// FencedRecoveryBatchSummary records progress of an explicitly invoked,
// bounded, fail-closed recovery pass. It never implies that unresolved
// transfers may be retried or that their nonces may be released.
type FencedRecoveryBatchSummary struct {
	Inspected  int
	Resolved   int
	Unresolved int
}

// ReconcileConfirmedSignedTransactionsFenced is an opt-in operator operation.
// It uses one caller-owned fence for a bounded snapshot of unresolved signed
// attempts, rechecks the fence for every claim, and stops at the first error.
// Missing/reverted/immature receipts remain unresolved; no broadcasts occur.
// The caller is responsible for acquiring, renewing and releasing the lease.
// This API is intentionally not connected to the production worker.
func (s *Store) ReconcileConfirmedSignedTransactionsFenced(ctx context.Context, client chain.ChainClient, minConfirmations uint64, token ReconciliationFence, maxClaims int) (FencedRecoveryBatchSummary, error) {
	var result FencedRecoveryBatchSummary
	// Iter433: a missing store is an operator error, never a panic.
	if s == nil || s.db == nil {
		return result, errors.New("fenced reconciliation requires sqlite store")
	}
	if nilChainClient328(client) || minConfirmations == 0 || minConfirmations > math.MaxInt64 || maxClaims <= 0 || maxClaims > 1000 || token.Generation <= 0 || !validFenceInput(token.Owner, time.Second) {
		return result, errors.New("invalid fenced reconciliation batch input")
	}
	// Iter751: a missing context must not panic during an operator recovery.
	if ctx == nil {
		return result, errors.New("fenced reconciliation requires context")
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if canonical, ok := client.(chain.CanonicalHeaderClient); !ok || nilReconciliationClient806(canonical) {
		return result, errors.New("fenced reconciliation requires canonical header RPC")
	}
	if err := s.validateReconciliationFenceRead321(ctx, token); err != nil {
		return result, fmt.Errorf("fenced reconciliation lease: %w", err)
	}
	attempts, err := s.listUnresolvedSignedAttemptsLimited323(ctx, maxClaims+1)
	if err != nil {
		return result, fmt.Errorf("list signed attempts: %w", err)
	}
	// Refuse a truncated snapshot: callers must know the full pending scope.
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if err := s.validateReconciliationFenceRead321(ctx, token); err != nil {
		return result, fmt.Errorf("fenced reconciliation lease lost after journal snapshot: %w", err)
	}
	if len(attempts) > maxClaims {
		return result, fmt.Errorf("fenced reconciliation has %d attempts, exceeds maxClaims %d", len(attempts), maxClaims)
	}
	// Iter336: enforce the exclusive sending contract before any RPC.
	if err := s.validateExclusiveRecoverySnapshot336(ctx, attempts); err != nil {
		return result, fmt.Errorf("fenced recovery preflight: %w", err)
	}
	seen := make(map[string]struct{}, len(attempts))
	for _, attempt := range attempts {
		if attempt.ClaimID == "" {
			return result, errors.New("empty claim identity in signed journal")
		}
		if _, duplicate := seen[attempt.ClaimID]; duplicate {
			return result, fmt.Errorf("duplicate signed journal claim %q", attempt.ClaimID)
		}
		seen[attempt.ClaimID] = struct{}{}
	}
	for _, attempt := range attempts {
		if err := ctx.Err(); err != nil {
			result.Unresolved = result.Inspected - result.Resolved
			return result, err
		}
		if err := s.validateReconciliationFenceRead321(ctx, token); err != nil {
			result.Unresolved = result.Inspected - result.Resolved
			return result, fmt.Errorf("fenced reconciliation lease lost: %w", err)
		}
		// Iter337: a previously valid snapshot cannot authorize a later RPC.
		// Recheck the live sending inventory and the signed journal identity.
		if err := s.validateExclusiveRecoverySnapshot336(ctx, attempts); err != nil {
			result.Unresolved = result.Inspected - result.Resolved
			return result, fmt.Errorf("fenced recovery snapshot changed: %w", err)
		}
		result.Inspected++
		// An unresolved receipt is not an error and is not permission to retry.
		// The durable observation remains available for operator investigation.
		inspected, observationID, err := s.inspectAndRecordSendingObservationWithID(ctx, client, attempt.ClaimID, minConfirmations, token)
		if err != nil {
			result.Unresolved = result.Inspected - result.Resolved
			return result, fmt.Errorf("inspect claim %q: %w", attempt.ClaimID, err)
		}
		if err := ctx.Err(); err != nil {
			result.Unresolved = result.Inspected - result.Resolved
			return result, err
		}
		if !inspected.Chain.ReceiptFound || !inspected.Chain.Confirmed || inspected.Chain.Reverted || inspected.Chain.Confirmations < minConfirmations {
			result.Unresolved++
			continue
		}
		// Reuse the exact persisted observation; perform one fresh canonical
		// inspection before fenced commit without writing duplicate evidence.
		if err := s.validateReconciliationFenceRead321(ctx, token); err != nil {
			result.Unresolved = result.Inspected - result.Resolved
			return result, fmt.Errorf("fenced reconciliation lease lost before confirmation: %w", err)
		}
		if err := s.resolveRecordedConfirmedInspection322(ctx, client, attempt.ClaimID, minConfirmations, token, inspected, observationID); err != nil {
			result.Unresolved = result.Inspected - result.Resolved
			return result, fmt.Errorf("resolve claim %q: %w", attempt.ClaimID, err)
		}
		result.Resolved++
	}
	// Iter364: even an empty batch or a final unresolved receipt must not
	// report success after the operator lease was lost during RPC activity.
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if err := s.validateReconciliationFenceRead321(ctx, token); err != nil {
		return result, fmt.Errorf("fenced reconciliation lease lost at completion: %w", err)
	}
	return result, nil
}

// validateReconciliationFenceRead321 checks the lease without changing it.
// State-changing operations independently revalidate under a writer lock.
func (s *Store) validateReconciliationFenceRead321(ctx context.Context, token ReconciliationFence) error {
	// Iter788: this helper is also used by operator preflights. Reject
	// malformed dependencies and tokens before opening a transaction;
	// no nil receiver, nil context, or cancelled context may reach SQL.
	if s == nil || s.db == nil || ctx == nil {
		return errors.New("reconciliation fence read requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if token.Generation <= 0 || !validFenceInput(token.Owner, time.Second) {
		return errors.New("invalid reconciliation fence read token")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	return ValidateReconciliationFenceTx(ctx, tx, token)
}
