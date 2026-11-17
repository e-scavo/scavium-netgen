package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// rejectLiveReconciliationFence356 serializes payout reservation against
// operator reconciliation using the same SQLite transaction snapshot.
// An invalid fence is corruption, not evidence that the lease is free.
func rejectLiveReconciliationFence356(ctx context.Context, tx *sql.Tx) error {
	var generation int64
	var owner, expiry string
	var generationType, ownerType, expiryType string
	if err := tx.QueryRowContext(ctx, `SELECT generation, owner, expires_at, typeof(generation), typeof(owner), typeof(expires_at) FROM reconciliation_fence WHERE id=1`).Scan(&generation, &owner, &expiry, &generationType, &ownerType, &expiryType); err != nil {
		return fmt.Errorf("inspect payout reconciliation fence: %w", err)
	}
	// Iter917: reservation must apply the same durable authority contract as
	// acquisition, renewal and transaction-scoped reconciliation. A parser-
	// accepted but noncanonical timestamp, or a malformed Unicode owner,
	// must never be interpreted as an expired/free operator fence.
	until, err := parseStoredFenceExpiry916(expiry)
	if err != nil || generation < 0 || generationType != "integer" || ownerType != "text" || expiryType != "text" ||
		(owner != "" && (!validFenceInput(owner, time.Second) || generation == 0)) ||
		!validUnownedFence918(owner, expiry) {
		return errors.New("invalid reconciliation fence blocks payout reservation")
	}
	if owner != "" && until.After(time.Now().UTC()) {
		return domain.ErrReconciliationFenceActive
	}
	return nil
}
