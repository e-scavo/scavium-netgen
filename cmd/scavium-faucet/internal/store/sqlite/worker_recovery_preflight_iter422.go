package sqlite

import (
	"context"
	"errors"
	"fmt"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// ConfirmedRecoveryPreflightConfig422 is explicit operator configuration for
// a fenced worker preflight. Live production startup and each worker batch
// enable this callback; dry-run does not need canonical receipt inspection.
type ConfirmedRecoveryPreflightConfig422 struct {
	Client           chain.ChainClient
	MinConfirmations uint64
	Owner            string
	LeaseTTL         time.Duration
	MaxClaims        int
}

// inspectRecoveryPreflightInventory424 performs an initial read-only inspection
// while the reconciliation fence is held. An inconsistent journal must not be
// modified by a reconciliation pass before the operator sees the anomaly.
func (s *Store) inspectRecoveryPreflightInventory424(ctx context.Context) error {
	// Iter2804: direct operator reconciliation must not race a durable
	// broadcast RPC window. App startup releases a stranded marker only
	// after canonical chain evidence; the store-level API must enforce the
	// same fail-closed boundary rather than relying on its caller.
	barrier, barrierErr := s.HasDurableBroadcastBarrier2770(ctx)
	if barrierErr != nil {
		return fmt.Errorf("recovery RPC barrier inspection: %w", barrierErr)
	}
	if barrier {
		return errors.New("recovery blocked by durable RPC broadcast barrier: canonical release required")
	}
	var remaining int
	inventory, err := s.inspectSendingRecoveryEvidenceWithCount886(ctx, &remaining)
	if err != nil {
		return fmt.Errorf("initial sending evidence: %w", err)
	}
	// Only a durable unresolved signed attempt can be considered by the
	// canonical receipt reconciler. Missing or already-resolved journals
	// require manual triage before any reconciliation writes occur.
	for _, item := range inventory {
		if item.Classification != SendingUnresolvedJournal || item.UnresolvedSignedAttemptCount != 1 || item.UnresolvedAttempt == nil {
			return fmt.Errorf("initial sending reservation %q requires manual review (%s)", item.ClaimID, item.Classification)
		}
	}
	// Iter886: both counts now come from the same committed snapshot.
	// A concurrent resolution cannot create a false inventory mismatch.
	if remaining != len(inventory) {
		return fmt.Errorf("initial signed journal inventory mismatch: %d unresolved attempts for %d sending reservations", remaining, len(inventory))
	}
	return ctx.Err()
}

// ConfirmedRecoveryPreflight422 binds the worker callback to the existing
// renewing, fenced SQLite reconciler. A successful inspection with unresolved
// attempts is NOT a green light for additional payout reservations.
// The returned callback never broadcasts or requeues any claim.
func (s *Store) ConfirmedRecoveryPreflight422(cfg ConfirmedRecoveryPreflightConfig422) func(context.Context) error {
	return func(ctx context.Context) error {
		if s == nil {
			return errors.New("confirmed recovery requires sqlite store")
		}
		if ctx == nil {
			return errors.New("confirmed recovery requires context")
		}
		summary, err := s.reconcileConfirmedSignedTransactionsRenewingWithCheck423(ctx, cfg.Client, cfg.MinConfirmations, cfg.Owner, cfg.LeaseTTL, cfg.MaxClaims, func(checkCtx context.Context) error {
			var remaining int
			inventory, inspectErr := s.inspectSendingRecoveryEvidenceWithCount886(checkCtx, &remaining)
			if inspectErr != nil {
				return fmt.Errorf("confirmed recovery sending inventory: %w", inspectErr)
			}
			if len(inventory) != 0 {
				return fmt.Errorf("confirmed recovery requires manual review of %d sending reservation(s): %s", len(inventory), inventory[0].Classification)
			}
			if remaining != 0 {
				return fmt.Errorf("confirmed recovery has %d unresolved signed journal entries: manual reconciliation required", remaining)
			}
			return checkCtx.Err()
		})
		if err != nil {
			return fmt.Errorf("confirmed recovery preflight: %w", err)
		}
		if summary.Unresolved != 0 || summary.Inspected != summary.Resolved {
			return fmt.Errorf("confirmed recovery left %d unresolved of %d inspected signed attempts: manual reconciliation required", summary.Unresolved, summary.Inspected)
		}
		return ctx.Err()
	}
}
