package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ReconciliationObservationAudit is a read-only, bounded audit of a claim's
// historical RPC observations. It cannot authorize a payout transition.
type ReconciliationObservationAudit struct {
	ClaimID               string
	Count                 int
	LatestID              int64
	LatestObservedAt      time.Time
	LatestFenceGeneration int64
	LatestFenceOwner      string
	LatestTxHash          string
	ReceiptSeen           bool
	ConfirmationSeen      bool
	ReversionSeen         bool
}

// AuditReconciliationObservations verifies a bounded history, including
// chronology and fence-generation monotonicity. A truncated audit is an error,
// never a successful partial result. Historical observations can disagree due
// to chain reorgs; no observation is treated as current chain authority.
func (s *Store) AuditReconciliationObservations(ctx context.Context, claimID string, maxRecords int) (*ReconciliationObservationAudit, error) {
	// Iter1047: malformed recovery readers must fail closed before opening SQLite.
	if s == nil || s.db == nil {
		return nil, errors.New("reconciliation audit requires sqlite store")
	}
	if ctx == nil {
		return nil, errors.New("recovery evidence requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if ctx == nil {
		return nil, errors.New("nil reconciliation audit context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if claimID == "" || maxRecords < 1 || maxRecords > 10000 {
		return nil, errors.New("invalid reconciliation audit bound")
	}
	// Keep the entire multi-page audit inside one SQLite read transaction.
	// Otherwise a concurrent writer could add or change rows between pages,
	// producing a result that never existed as one database snapshot.
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	audit := &ReconciliationObservationAudit{ClaimID: claimID}
	var lastAt time.Time
	// One generation is a single lease acquisition: its owner cannot change.
	// This map is bounded by maxRecords and belongs to this SQLite snapshot.
	ownersByGeneration := make(map[int64]string)
	for audit.Count < maxRecords {
		limit := maxRecords - audit.Count
		if limit > 100 {
			limit = 100
		}
		page, err := listReconciliationObservationsTx(ctx, tx, claimID, audit.LatestID, limit)
		if err != nil {
			return nil, fmt.Errorf("audit observation page: %w", err)
		}
		if len(page) == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if err := tx.Commit(); err != nil {
				return nil, err
			}
			return audit, nil
		}
		for _, rec := range page {
			if !lastAt.IsZero() && rec.ObservedAt.Before(lastAt) {
				return nil, errors.New("reconciliation observation chronology regressed")
			}
			if audit.Count > 0 && rec.FenceGeneration < audit.LatestFenceGeneration {
				return nil, errors.New("reconciliation observation fence generation regressed")
			}
			if owner, seen := ownersByGeneration[rec.FenceGeneration]; seen && owner != rec.FenceOwner {
				return nil, errors.New("reconciliation observation fence generation has conflicting owners")
			}
			ownersByGeneration[rec.FenceGeneration] = rec.FenceOwner
			if audit.Count > 0 && rec.TxHash != audit.LatestTxHash {
				return nil, errors.New("reconciliation observation signed transaction identity changed")
			}
			audit.Count++
			audit.LatestID = rec.ID
			audit.LatestObservedAt = rec.ObservedAt
			audit.LatestFenceGeneration = rec.FenceGeneration
			audit.LatestFenceOwner = rec.FenceOwner
			audit.LatestTxHash = rec.TxHash
			audit.ReceiptSeen = audit.ReceiptSeen || rec.ReceiptFound
			audit.ConfirmationSeen = audit.ConfirmationSeen || rec.Confirmed
			audit.ReversionSeen = audit.ReversionSeen || rec.Reverted
			lastAt = rec.ObservedAt
		}
	}
	// Check for another record rather than silently declaring a bounded audit complete.
	extra, err := listReconciliationObservationsTx(ctx, tx, claimID, audit.LatestID, 1)
	if err != nil {
		return nil, err
	}
	if len(extra) != 0 {
		return nil, errors.New("reconciliation observation audit bound exceeded")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return audit, nil
}
