package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ReconciliationObservationRecord is immutable historical RPC evidence.
// It is not proof of current chain finality and cannot authorize a payout retry.
type ReconciliationObservationRecord struct {
	ID              int64
	ClaimID         string
	TxHash          string
	FenceGeneration int64
	FenceOwner      string
	ReceiptFound    bool
	Confirmed       bool
	Reverted        bool
	ObservedAt      time.Time
}

// ListReconciliationObservations reads a bounded historical page in one SQLite
// snapshot. It rejects corrupted physical storage types and impossible RPC flags.
// Historical observations are not required to match the current payout state.
// CAST in the WHERE predicate is intentional: SQLite BLOB claim identifiers
// must be included in the candidate page and rejected, not silently hidden.
func (s *Store) ListReconciliationObservations(ctx context.Context, claimID string, afterID int64, limit int) ([]ReconciliationObservationRecord, error) {
	// Iter1047: malformed recovery readers must fail closed before opening SQLite.
	if s == nil || s.db == nil {
		return nil, errors.New("reconciliation observation page requires sqlite store")
	}
	if ctx == nil {
		return nil, errors.New("recovery evidence requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if claimID == "" || afterID < 0 || limit < 1 || limit > 100 {
		return nil, errors.New("invalid reconciliation observation page")
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	out, err := listReconciliationObservationsTx(ctx, tx, claimID, afterID, limit)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

// listReconciliationObservationsTx uses the caller's snapshot. The caller
// must validate pagination arguments before invoking this helper.
func listReconciliationObservationsTx(ctx context.Context, tx *sql.Tx, claimID string, afterID int64, limit int) ([]ReconciliationObservationRecord, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id,claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at,
 typeof(id),typeof(claim_id),typeof(tx_hash),typeof(fence_generation),typeof(fence_owner),typeof(receipt_found),typeof(confirmed),typeof(reverted),typeof(observed_at)
 FROM reconciliation_observations WHERE CAST(claim_id AS TEXT)=? AND id>? ORDER BY id LIMIT ?`, claimID, afterID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]ReconciliationObservationRecord, 0, limit)
	for rows.Next() {
		var r ReconciliationObservationRecord
		var receipt, confirmed, reverted int64
		var stamp string
		var kinds [9]string
		err = rows.Scan(&r.ID, &r.ClaimID, &r.TxHash, &r.FenceGeneration, &r.FenceOwner, &receipt, &confirmed, &reverted, &stamp,
			&kinds[0], &kinds[1], &kinds[2], &kinds[3], &kinds[4], &kinds[5], &kinds[6], &kinds[7], &kinds[8])
		if err != nil {
			break
		}
		r.ObservedAt, err = time.Parse(time.RFC3339Nano, stamp)
		if err != nil {
			break
		}
		if kinds != [9]string{"integer", "text", "text", "integer", "text", "integer", "integer", "integer", "text"} ||
			r.ID <= afterID || r.ID <= 0 || r.ClaimID != claimID || r.TxHash == "" || r.FenceGeneration <= 0 || r.FenceOwner == "" ||
			receipt < 0 || receipt > 1 || confirmed < 0 || confirmed > 1 || reverted < 0 || reverted > 1 ||
			(receipt == 0 && (confirmed != 0 || reverted != 0)) || (confirmed == 1 && reverted == 1) ||
			r.ObservedAt.IsZero() || r.ObservedAt.After(time.Now().UTC()) {
			err = errors.New("corrupt reconciliation observation history")
			break
		}
		r.ReceiptFound, r.Confirmed, r.Reverted = receipt == 1, confirmed == 1, reverted == 1
		out = append(out, r)
	}
	if err == nil {
		err = rows.Err()
	}
	closeErr := rows.Close()
	if err != nil {
		return nil, fmt.Errorf("reconciliation observation page: %w", err)
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return out, nil
}
