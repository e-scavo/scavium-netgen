package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// SendingRecoveryEvidence is read-only evidence for operator triage. None of
// these categories authorizes release, retry or broadcast of a payout.
type SendingRecoveryEvidence struct {
	ClaimID                      string
	UpdatedAt                    time.Time
	SignedAttemptCount           int
	UnresolvedSignedAttemptCount int
	Classification               string
}

const (
	SendingNoJournal         = "unknown_broadcast_no_journal"
	SendingUnresolvedJournal = "signed_attempt_unresolved"
	SendingResolvedJournal   = "signed_history_resolved_but_sending"
)

// InspectSendingRecoveryEvidence uses one SQLite read transaction so request
// state and journal counts describe the same snapshot. It intentionally does
// not read signed transaction bytes or modify any state.
func (s *Store) InspectSendingRecoveryEvidence(ctx context.Context) ([]SendingRecoveryEvidence, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin sending inspection: %w", err)
	}
	defer tx.Rollback()
	// A journal detached from an active sending reservation is a separate
	// recovery hazard. Do not present a clean sending inventory while such
	// evidence exists elsewhere in the same database.
	var detachedClaim string
	err = tx.QueryRowContext(ctx, `SELECT a.claim_id FROM signed_transaction_attempts a
	 LEFT JOIN requests r ON r.id = a.claim_id
	 WHERE a.resolved_at IS NULL AND (r.id IS NULL OR r.status <> 'sending')
	 ORDER BY a.claim_id LIMIT 1`).Scan(&detachedClaim)
	if err == nil {
		return nil, fmt.Errorf("unresolved signed journal outside sending reservation for claim %q", detachedClaim)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect detached signed journal: %w", err)
	}
	rows, err := tx.QueryContext(ctx, `SELECT r.id, r.updated_at,
 (SELECT COUNT(*) FROM signed_transaction_attempts a WHERE a.claim_id=r.id),
 (SELECT COUNT(*) FROM signed_transaction_attempts a WHERE a.claim_id=r.id AND a.resolved_at IS NULL)
 FROM requests r WHERE r.status='sending' ORDER BY r.updated_at, r.id`)
	if err != nil {
		return nil, fmt.Errorf("query sending evidence: %w", err)
	}
	result := make([]SendingRecoveryEvidence, 0)
	for rows.Next() {
		var item SendingRecoveryEvidence
		var timestamp string
		if err := rows.Scan(&item.ClaimID, &timestamp, &item.SignedAttemptCount, &item.UnresolvedSignedAttemptCount); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan sending evidence: %w", err)
		}
		if item.ClaimID == "" || item.SignedAttemptCount < 0 || item.UnresolvedSignedAttemptCount < 0 || item.UnresolvedSignedAttemptCount > item.SignedAttemptCount {
			rows.Close()
			return nil, fmt.Errorf("invalid sending evidence metadata")
		}
		item.UpdatedAt, err = time.Parse(time.RFC3339Nano, timestamp)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("invalid sending evidence timestamp: %w", err)
		}
		switch {
		case item.UnresolvedSignedAttemptCount > 0:
			item.Classification = SendingUnresolvedJournal
		case item.SignedAttemptCount > 0:
			item.Classification = SendingResolvedJournal
		default:
			item.Classification = SendingNoJournal
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate sending evidence: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close sending evidence: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("finish sending inspection: %w", err)
	}
	return result, nil
}
