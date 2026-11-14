package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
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
	// The payout reservation contract permits at most one sending claim per
	// database. Multiple rows indicate a legacy or out-of-band violation;
	// return an error rather than an apparently actionable inventory.
	var sendingCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE status = 'sending'`).Scan(&sendingCount); err != nil {
		return nil, fmt.Errorf("count active sending reservations: %w", err)
	}
	if sendingCount > 1 {
		return nil, fmt.Errorf("exclusive payout invariant violated: %d sending reservations", sendingCount)
	}
	// An unresolved signed nonce cannot safely belong to two different
	// claims for the same chain and sender. This is diagnostic only: do not
	// infer that either transaction was or was not broadcast.
	var collisionChain int64
	var collisionSender string
	var collisionNonce int64
	err = tx.QueryRowContext(ctx, `SELECT chain_id, LOWER(TRIM(sender_address)), nonce
	 FROM signed_transaction_attempts WHERE resolved_at IS NULL
	 GROUP BY chain_id, LOWER(TRIM(sender_address)), nonce
	 HAVING COUNT(DISTINCT claim_id) > 1
	 ORDER BY chain_id, LOWER(TRIM(sender_address)), nonce LIMIT 1`).Scan(&collisionChain, &collisionSender, &collisionNonce)
	if err == nil {
		return nil, fmt.Errorf("unresolved signed nonce collision (chain=%d sender=%q nonce=%d)", collisionChain, collisionSender, collisionNonce)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect unresolved signed nonce collisions: %w", err)
	}
	// A transaction hash must identify a single journal entry, including when
	// case differs or both entries belong to the same claim. Duplicate rows
	// can conceal inconsistent resolution evidence.
	var duplicateHash string
	err = tx.QueryRowContext(ctx, `SELECT LOWER(TRIM(tx_hash)) FROM signed_transaction_attempts
	 GROUP BY LOWER(TRIM(tx_hash)) HAVING COUNT(*) > 1
	 ORDER BY LOWER(TRIM(tx_hash)) LIMIT 1`).Scan(&duplicateHash)
	if err == nil {
		return nil, fmt.Errorf("duplicate signed transaction hash: %q", duplicateHash)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect duplicate signed transaction hashes: %w", err)
	}
	// A journal detached from an active sending reservation is a separate
	// recovery hazard. Do not present a clean sending inventory while such
	// evidence exists elsewhere in the same database.
	var detachedClaim string
	err = tx.QueryRowContext(ctx, `SELECT a.claim_id FROM signed_transaction_attempts a
	 LEFT JOIN requests r ON r.id = a.claim_id
	 WHERE a.resolved_at IS NULL AND (r.id IS NULL OR r.status IS NULL OR r.status <> 'sending')
	 ORDER BY a.claim_id LIMIT 1`).Scan(&detachedClaim)
	if err == nil {
		return nil, fmt.Errorf("unresolved signed journal outside sending reservation for claim %q", detachedClaim)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect detached signed journal: %w", err)
	}
	// Even a resolved signed journal must retain its parent claim. An orphan
	// cannot be audited against the original payout and must not be silently
	// treated as harmless historical evidence.
	var orphanClaim string
	err = tx.QueryRowContext(ctx, `SELECT a.claim_id FROM signed_transaction_attempts a
	 LEFT JOIN requests r ON r.id = a.claim_id
	 WHERE r.id IS NULL ORDER BY a.claim_id LIMIT 1`).Scan(&orphanClaim)
	if err == nil {
		return nil, fmt.Errorf("signed journal references missing claim %q", orphanClaim)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect signed journal claim references: %w", err)
	}
	// A queued claim with ANY signed history is unsafe to pay again, even
	// when resolved_at is populated. A resolved journal records a previously
	// confirmed payout, not authorization to repeat it.
	var replayClaim string
	err = tx.QueryRowContext(ctx, `SELECT a.claim_id FROM signed_transaction_attempts a
	 JOIN requests r ON r.id = a.claim_id
	 WHERE r.status = 'queued' ORDER BY a.claim_id LIMIT 1`).Scan(&replayClaim)
	if err == nil {
		return nil, fmt.Errorf("queued claim has signed payout history (possible replay) for claim %q", replayClaim)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect queued payout replay risk: %w", err)
	}
	// An empty resolved_at is not a valid resolution marker, and more than
	// one unresolved signed attempt for one claim violates the journal
	// invariant. Neither condition may be reported as a recoverable case.
	var corruptClaim string
	err = tx.QueryRowContext(ctx, `SELECT claim_id FROM signed_transaction_attempts
	 WHERE claim_id IS NULL OR TRIM(claim_id) = ''
	 OR resolved_at = '' OR tx_hash IS NULL OR TRIM(tx_hash) = ''
	 OR signed_tx IS NULL OR length(signed_tx) = 0
	 OR typeof(signed_tx) <> 'blob'
	 OR sender_address IS NULL OR TRIM(sender_address) = ''
	 OR prepared_at IS NULL OR TRIM(prepared_at) = ''
	 OR nonce IS NULL OR nonce < 0 OR chain_id IS NULL OR chain_id <= 0
  OR claim_id <> TRIM(claim_id)
	 GROUP BY claim_id ORDER BY claim_id LIMIT 1`).Scan(&corruptClaim)
	if err == nil {
		return nil, fmt.Errorf("invalid signed journal metadata for claim %q", corruptClaim)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect signed journal metadata: %w", err)
	}
	// SQL non-empty checks cannot establish that operator timestamps are
	// parseable. Validate the journal's complete timestamp set in the same
	// read snapshot before returning any recovery classification.
	journalRows, err := tx.QueryContext(ctx, `SELECT claim_id, prepared_at, resolved_at, typeof(prepared_at), typeof(resolved_at) FROM signed_transaction_attempts`)
	if err != nil {
		return nil, fmt.Errorf("read journal timestamps: %w", err)
	}
	for journalRows.Next() {
		var claimID, prepared string
		var resolved sql.NullString
		var preparedType, resolvedType string
		if err := journalRows.Scan(&claimID, &prepared, &resolved, &preparedType, &resolvedType); err != nil {
			journalRows.Close()
			return nil, fmt.Errorf("scan journal timestamps: %w", err)
		}
		if preparedType != "text" || (resolvedType != "text" && resolvedType != "null") {
			journalRows.Close()
			return nil, fmt.Errorf("non-text journal timestamps for claim %q", claimID)
		}
		preparedTime, err := time.Parse(time.RFC3339Nano, prepared)
		if err != nil {
			journalRows.Close()
			return nil, fmt.Errorf("invalid journal preparation timestamp for claim %q: %w", claimID, err)
		}
		if resolved.Valid {
			resolvedTime, err := time.Parse(time.RFC3339Nano, resolved.String)
			if err != nil {
				journalRows.Close()
				return nil, fmt.Errorf("invalid journal resolution timestamp for claim %q: %w", claimID, err)
			}
			if resolvedTime.Before(preparedTime) {
				journalRows.Close()
				return nil, fmt.Errorf("journal resolution precedes preparation for claim %q", claimID)
			}
		}
	}
	if err := journalRows.Err(); err != nil {
		journalRows.Close()
		return nil, fmt.Errorf("iterate journal timestamps: %w", err)
	}
	if err := journalRows.Close(); err != nil {
		return nil, fmt.Errorf("close journal timestamps: %w", err)
	}
	err = tx.QueryRowContext(ctx, `SELECT claim_id FROM signed_transaction_attempts
	 WHERE resolved_at IS NULL GROUP BY claim_id HAVING COUNT(*) > 1
	 ORDER BY claim_id LIMIT 1`).Scan(&corruptClaim)
	if err == nil {
		return nil, fmt.Errorf("multiple unresolved signed attempts for claim %q", corruptClaim)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect signed journal uniqueness: %w", err)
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
		if strings.TrimSpace(item.ClaimID) == "" || strings.TrimSpace(item.ClaimID) != item.ClaimID || item.SignedAttemptCount < 0 || item.UnresolvedSignedAttemptCount < 0 || item.UnresolvedSignedAttemptCount > item.SignedAttemptCount {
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
