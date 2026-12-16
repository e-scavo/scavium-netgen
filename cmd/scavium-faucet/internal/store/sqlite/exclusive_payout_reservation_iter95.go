package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// DequeueOneForPayout atomically reserves at most one claim across all SQLite
// connections sharing this database. Unlike the legacy batch dequeue, this
// method refuses a second reservation while ANY claim is already sending.
// The worker uses this path to avoid nonce races between independent processes.
func (s *Store) DequeueOneForPayout(ctx context.Context) ([]domain.Claim, error) {
	// Iter466: the public reservation entrypoint must fail before a nil
	// context reaches the retry timer or a nil store dereferences its DB.
	if s == nil || s.db == nil {
		return nil, errors.New("exclusive payout reservation requires sqlite store")
	}
	if ctx == nil {
		return nil, errors.New("exclusive payout reservation requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Retry only positively rolled-back contention, with a fresh transaction.
	// Fast WAL upgrade BUSY (including primary 5 before the competing writer
	// commits) may clear in milliseconds. If a call already waited, defer to
	// a fresh poll instead of multiplying the connection's busy_timeout.
	// Never retry a COMMIT error or a mixed/ambiguous failure.
	for attempt := 0; ; attempt++ {
		start := time.Now()
		claims, err := s.dequeueOneForPayoutAttempt(ctx)
		busy, safe := err.(*domain.QueueContention6572_1)
		if len(claims) != 0 || !safe || busy.Stage() != domain.QueueReserve6572_1 ||
			time.Since(start) >= 250*time.Millisecond || attempt >= 3 {
			return claims, err
		}
		timer := time.NewTimer(time.Duration(attempt+1) * 25 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

func isSQLiteBusyReservation(err error) bool {
	// modernc.org/sqlite exposes SQLite's primary result code through Code().
	// SQLITE_BUSY=5, including extended busy snapshot codes with low byte 5.
	var coded interface{ Code() int }
	return errors.As(err, &coded) && coded.Code()&0xff == 5
}

func (s *Store) dequeueOneForPayoutAttempt(ctx context.Context) (_ []domain.Claim, resultErr error) {
	reservationNow := time.Now().UTC()
	now := formatTime(reservationNow)
	// Pin the connection so a failed COMMIT/rollback cannot return an
	// unknown transaction state to another HTTP or worker operation.
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return nil, queueBeginError6572_1(domain.QueueReserve6572_1, err)
	}
	defer conn.Close()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, queueBeginError6572_1(domain.QueueReserve6572_1, fmt.Errorf("begin exclusive payout reservation: %w", err))
	}
	commitAttempted := false
	defer finishQueueTx6572_1(conn, tx, domain.QueueReserve6572_1, &commitAttempted, &resultErr)
	// Iter173: validate the entire queued inventory and select an eligible
	// candidate in one snapshot scan. This replaces two full queue scans while
	// retaining fail-closed validation of deferred and ineligible claims.
	candidateID, err := inspectAndSelectQueuedPayout(ctx, tx, reservationNow)
	if err != nil {
		return nil, err
	}
	// Iter182: inspect active sending inventory before attempting a new
	// reservation. The UPDATE predicate alone reports no rows both when a
	// legitimate sender is active and when legacy writers created multiple
	// senders. Detect corruption explicitly even with eligible queued work.
	if err := inspectExclusiveSendingInventory(ctx, tx); err != nil {
		return nil, err
	}
	// Iter356: never reserve a payout while a live operator reconciliation
	// owns the database fence. Check within this reservation transaction.
	if err := rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return nil, err
	}
	// Iter200: the journal's metadata, timestamps, and cross-row blockers are
	// validated in one transaction-snapshot pass before any write attempt.
	if err := inspectPayoutReservationBlockers(ctx, tx); err != nil {
		return nil, err
	}
	// Iter194: an empty/deferred-only queue has no candidate to reserve.
	// Inspect blockers without issuing an UPDATE that cannot match a row.
	// This avoids needless SQLite write intent on the normal idle poll.
	if candidateID == "" {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		commitAttempted = true
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return nil, nil
	}
	// A single conditional UPDATE makes the sending-state predicate part of the
	// write itself; competing writers cannot both successfully reserve a claim.
	var reservedID string
	err = tx.QueryRowContext(ctx, `
 UPDATE requests SET status = ?, updated_at = ?
 WHERE id = ? AND status = ?
 AND NOT EXISTS (SELECT 1 FROM requests WHERE status = ?)
 -- Iter1818: the reconciliation fence was validated in this same SQLite
 -- snapshot by rejectLiveReconciliationFence356 using canonical UTC timestamps
 -- and nanosecond-precision Go instants. Repeating its expiry predicate
 -- with julianday('now') rounds near expiry and can contradict that decision.
 -- WAL snapshot promotion rejects competing lease writers (SQLITE_BUSY),
 -- causing the entire reservation transaction to restart and revalidate.
 -- No SQL time-based authorization is permitted here.
 AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts WHERE resolved_at IS NULL)
 AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts a JOIN requests r ON r.id=a.claim_id WHERE r.status=?)
 AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts a LEFT JOIN requests r ON r.id=a.claim_id WHERE r.id IS NULL)
 -- Iter158: fail closed on an unresolved nonce owned by multiple claims,
 -- including case variants of the sender address.
 AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts
   WHERE resolved_at IS NULL
   GROUP BY chain_id, LOWER(TRIM(sender_address)), nonce
   HAVING COUNT(DISTINCT claim_id) > 1)
 -- Iter140: reject case-insensitive duplicate hashes even in resolved history.
 AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts
   GROUP BY LOWER(TRIM(tx_hash)) HAVING COUNT(*) > 1)
 -- Iter141: reject corrupt journal metadata introduced after startup preflight.
 AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts
   WHERE claim_id IS NULL OR TRIM(claim_id) = '' OR claim_id <> TRIM(claim_id)
     OR tx_hash IS NULL OR TRIM(tx_hash) = ''
     OR signed_tx IS NULL OR LENGTH(signed_tx) = 0
     OR typeof(signed_tx) <> 'blob'
     OR sender_address IS NULL OR TRIM(sender_address) = ''
     OR prepared_at IS NULL OR TRIM(prepared_at) = ''
     OR resolved_at = '' OR nonce IS NULL OR nonce < 0
     OR chain_id IS NULL OR chain_id <= 0)
 -- Iter1829: inspectPayoutReservationBlockers above has already parsed
 -- every historical preparation/resolution as RFC3339Nano Go instants and
 -- rejected malformed or reversed chronology in this same transaction.
 -- Do not repeat the check using SQLite julianday(): its millisecond rounding
 -- can contradict valid nanosecond evidence. WAL snapshot promotion fails
 -- on competing writes, so the validated snapshot cannot silently change.
 RETURNING id
 `, string(domain.ClaimStatusSending), now, candidateID,
		string(domain.ClaimStatusQueued), string(domain.ClaimStatusSending), string(domain.ClaimStatusQueued)).Scan(&reservedID)
	if errors.Is(err, sql.ErrNoRows) {
		// Iter203: the journal was already inspected above in this same
		// transaction snapshot. Repeating the full scan here cannot observe
		// new committed rows, and the conditional UPDATE has already enforced
		// its independent SQL guards. Preserve fail-closed behavior without
		// an unnecessary second full journal traversal.
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		commitAttempted = true
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reserve exclusive payout: %w", err)
	}
	// Iter167: SQLite julianday rounds to millisecond precision. A queued
	// retry scheduled just after now can therefore be selected early. Verify
	// the selected schedule at full Go timestamp precision before committing
	// the sending transition. A failed check rolls back the entire reservation.
	if err := validateReservedPayoutSchedule(ctx, tx, reservedID, reservationNow); err != nil {
		return nil, err
	}
	// Iter162: the newly reserved claim must itself have valid chronology.
	// A malformed queued claim must never become a committed sending claim.
	if err := validateReservedPayoutClaim(ctx, tx, reservedID); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT id, address, token_id, token_symbol, token_type, token_address, token_decimals, amount_wei, status, reason, retry_count, next_attempt_at, campaign_id, invitation_code, created_at, updated_at FROM requests WHERE id = ? AND status = ?`, reservedID, string(domain.ClaimStatusSending))
	if err != nil {
		return nil, err
	}
	var claims []domain.Claim
	for rows.Next() {
		claim, err := scanClaim(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		claims = append(claims, claim)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if len(claims) != 1 {
		return nil, fmt.Errorf("exclusive payout expected one reservation, got %d", len(claims))
	}
	// Iter996: a canceled reservation must not intentionally commit a sending
	// transition after its final validation and claim materialization.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	commitAttempted = true
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return claims, nil
}

// inspectPayoutReservationBlockers validates every signed attempt and all
// cross-row replay, nonce, and parent invariants in one SQLite snapshot scan.
// This is read-only. SQL UPDATE guards remain as defense in depth.
func inspectPayoutReservationBlockers(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, `SELECT a.claim_id, a.tx_hash,
   typeof(a.signed_tx), length(a.signed_tx), a.chain_id,
   a.sender_address, a.nonce, a.prepared_at, a.resolved_at,
   typeof(a.prepared_at), typeof(a.resolved_at), r.id, r.status,
   typeof(a.claim_id), typeof(a.tx_hash), typeof(a.sender_address)
   FROM signed_transaction_attempts a LEFT JOIN requests r ON r.id=a.claim_id`)
	if err != nil {
		return fmt.Errorf("inspect payout signed journal: %w", err)
	}
	defer rows.Close()
	seenHashes := make(map[string]struct{})
	nonceOwners := make(map[string]string)
	var unresolvedClaim, replayClaim, orphanClaim, duplicateHash string
	var collisionDescription string
	for rows.Next() {
		var claimID, payloadType, preparedType, resolvedType string
		var claimType, hashType, senderType string
		var txHash, sender, prepared, resolved, parentID, status sql.NullString
		var payloadLength, chainID, nonce sql.NullInt64
		if err := rows.Scan(&claimID, &txHash, &payloadType, &payloadLength,
			&chainID, &sender, &nonce, &prepared, &resolved, &preparedType,
			&resolvedType, &parentID, &status, &claimType, &hashType, &senderType); err != nil {
			return fmt.Errorf("scan payout signed journal: %w", err)
		}
		// Iter207: SQLite TEXT affinity does not prevent BLOB values from being
		// stored by legacy writers or manual repair. Reject physical type
		// corruption before interpreting identifiers or signer metadata.
		if claimType != "text" || hashType != "text" || senderType != "text" {
			return fmt.Errorf("exclusive payout blocked by non-text signed journal identity for claim %q", claimID)
		}
		if claimID == "" || claimID != strings.TrimSpace(claimID) ||
			!txHash.Valid || strings.TrimSpace(txHash.String) == "" ||
			payloadType != "blob" || !payloadLength.Valid || payloadLength.Int64 <= 0 ||
			!nonce.Valid || nonce.Int64 < 0 || !sender.Valid || strings.TrimSpace(sender.String) == "" ||
			!chainID.Valid || chainID.Int64 <= 0 {
			return fmt.Errorf("exclusive payout blocked by corrupt signed journal metadata for claim %q", claimID)
		}
		if preparedType != "text" || (resolvedType != "text" && resolvedType != "null") || !prepared.Valid {
			return fmt.Errorf("exclusive payout blocked by non-text signed journal timestamps for claim %q", claimID)
		}
		p, err := time.Parse(time.RFC3339Nano, prepared.String)
		if err != nil {
			return fmt.Errorf("exclusive payout blocked by non-RFC3339 signed journal preparation for claim %q: %w", claimID, err)
		}
		// Iter1845: do not authorize a new payout using impossible historical
		// journal timestamps merely because Go can parse year zero.
		if p.Year() < 2000 {
			return fmt.Errorf("exclusive payout blocked by pre-EVM journal preparation for claim %q", claimID)
		}
		if resolved.Valid {
			r, err := time.Parse(time.RFC3339Nano, resolved.String)
			if err != nil {
				return fmt.Errorf("exclusive payout blocked by non-RFC3339 signed journal resolution for claim %q: %w", claimID, err)
			}
			if r.Year() < 2000 {
				return fmt.Errorf("exclusive payout blocked by pre-EVM journal resolution for claim %q", claimID)
			}
			if r.Before(p) {
				return fmt.Errorf("exclusive payout blocked by subsecond signed journal resolution before preparation for claim %q", claimID)
			}
		}
		canonicalHash := strings.ToLower(strings.TrimSpace(txHash.String))
		if _, exists := seenHashes[canonicalHash]; exists && duplicateHash == "" {
			duplicateHash = canonicalHash
		}
		seenHashes[canonicalHash] = struct{}{}
		if !parentID.Valid && orphanClaim == "" {
			orphanClaim = claimID
		}
		if status.Valid && status.String == string(domain.ClaimStatusQueued) && replayClaim == "" {
			replayClaim = claimID
		}
		if !resolved.Valid {
			if unresolvedClaim == "" {
				unresolvedClaim = claimID
			}
			nonceKey := fmt.Sprintf("%d/%s/%d", chainID.Int64, strings.ToLower(strings.TrimSpace(sender.String)), nonce.Int64)
			if owner, exists := nonceOwners[nonceKey]; exists && owner != claimID && collisionDescription == "" {
				collisionDescription = nonceKey
			}
			nonceOwners[nonceKey] = claimID
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate payout signed journal: %w", err)
	}
	if collisionDescription != "" {
		return fmt.Errorf("exclusive payout blocked by unresolved nonce collision %s", collisionDescription)
	}
	if duplicateHash != "" {
		return fmt.Errorf("exclusive payout blocked by duplicate signed transaction hash %q", duplicateHash)
	}
	if unresolvedClaim != "" {
		return fmt.Errorf("exclusive payout blocked by %w: claim %s", ErrUnresolvedSignedTransaction, unresolvedClaim)
	}
	if replayClaim != "" {
		return fmt.Errorf("exclusive payout blocked by queued signed history for claim %q", replayClaim)
	}
	if orphanClaim != "" {
		return fmt.Errorf("exclusive payout blocked by orphan signed journal for claim %q", orphanClaim)
	}
	return nil
}

// inspectExclusiveSendingInventory checks active reservations in the same
// SQLite snapshot as the subsequent conditional UPDATE. It is read-only and
// never clears or retries a sender; the normal single-sender state is allowed.
func inspectExclusiveSendingInventory(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, `SELECT id, created_at, updated_at, typeof(created_at), typeof(updated_at) FROM requests WHERE status = ? LIMIT 2`, string(domain.ClaimStatusSending))
	if err != nil {
		return fmt.Errorf("inspect active sending inventory: %w", err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		count++
		if count > 1 {
			return fmt.Errorf("exclusive payout invariant violated: multiple sending reservations")
		}
		var id, created, updated, createdType, updatedType string
		if err := rows.Scan(&id, &created, &updated, &createdType, &updatedType); err != nil {
			return fmt.Errorf("scan active sending reservation: %w", err)
		}
		if createdType != "text" || updatedType != "text" {
			return fmt.Errorf("exclusive payout blocked by non-text sending timestamps for claim %q", id)
		}
		if id == "" || id != strings.TrimSpace(id) {
			return fmt.Errorf("exclusive payout blocked by noncanonical sending claim id %q", id)
		}
		c, err := time.Parse(time.RFC3339Nano, created)
		if err != nil {
			return fmt.Errorf("exclusive payout blocked by invalid sending creation timestamp for claim %q: %w", id, err)
		}
		u, err := time.Parse(time.RFC3339Nano, updated)
		if err != nil {
			return fmt.Errorf("exclusive payout blocked by invalid sending update timestamp for claim %q: %w", id, err)
		}
		if u.Before(c) {
			return fmt.Errorf("exclusive payout blocked by sending update preceding creation for claim %q", id)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate active sending inventory: %w", err)
	}
	return nil
}

// inspectAndSelectQueuedPayout validates every queued claim and chooses the
// oldest eligible one in a single transaction-snapshot scan. A malformed
// deferred claim is an error, never a reason to silently skip a queue entry.
// The ordering is by created_at instant and then claim ID (not text timestamps).
// Iter179: the selection comparison is order-independent, so SQLite must not
// sort the full inventory by ID before streaming it (potential temp B-tree).
func inspectAndSelectQueuedPayout(ctx context.Context, tx *sql.Tx, now time.Time) (string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, created_at, updated_at, next_attempt_at, typeof(created_at), typeof(updated_at), typeof(next_attempt_at) FROM requests WHERE status = ?`, string(domain.ClaimStatusQueued))
	if err != nil {
		return "", fmt.Errorf("inspect queued payout inventory: %w", err)
	}
	defer rows.Close()
	var selected string
	var earliest time.Time
	for rows.Next() {
		var id, created, updated string
		var next sql.NullString
		var createdType, updatedType, nextType string
		if err := rows.Scan(&id, &created, &updated, &next, &createdType, &updatedType, &nextType); err != nil {
			return "", fmt.Errorf("scan queued payout inventory: %w", err)
		}
		if createdType != "text" || updatedType != "text" || (nextType != "text" && nextType != "null") {
			return "", fmt.Errorf("exclusive payout blocked by non-text queued timestamps for claim %q (created=%s updated=%s next=%s)", id, createdType, updatedType, nextType)
		}
		if id == "" || id != strings.TrimSpace(id) {
			return "", fmt.Errorf("exclusive payout blocked by noncanonical queued claim id %q", id)
		}
		c, err := time.Parse(time.RFC3339Nano, created)
		if err != nil {
			return "", fmt.Errorf("exclusive payout blocked by invalid queued claim created_at for %q: %w", id, err)
		}
		u, err := time.Parse(time.RFC3339Nano, updated)
		if err != nil {
			return "", fmt.Errorf("exclusive payout blocked by invalid queued claim updated_at for %q: %w", id, err)
		}
		if u.Before(c) {
			return "", fmt.Errorf("exclusive payout blocked by queued claim update preceding creation for %q", id)
		}
		eligible := true
		if next.Valid {
			scheduled, err := time.Parse(time.RFC3339Nano, next.String)
			if err != nil {
				return "", fmt.Errorf("exclusive payout blocked by invalid next_attempt_at for claim %q: %w", id, err)
			}
			eligible = !scheduled.After(now)
		}
		if eligible && (selected == "" || c.Before(earliest) || (c.Equal(earliest) && id < selected)) {
			selected, earliest = id, c
		}
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("iterate queued payout inventory: %w", err)
	}
	return selected, nil
}

func validateReservedPayoutClaim(ctx context.Context, tx *sql.Tx, id string) error {
	var storedID, created, updated string
	if err := tx.QueryRowContext(ctx, `SELECT id, created_at, updated_at FROM requests WHERE id = ? AND status = ?`, id, string(domain.ClaimStatusSending)).Scan(&storedID, &created, &updated); err != nil {
		return fmt.Errorf("inspect newly reserved payout claim: %w", err)
	}
	if storedID == "" || storedID != strings.TrimSpace(storedID) {
		return fmt.Errorf("exclusive payout blocked by noncanonical reserved claim id %q", storedID)
	}
	c, err := time.Parse(time.RFC3339Nano, created)
	if err != nil {
		return fmt.Errorf("exclusive payout blocked by invalid reserved claim creation for %q: %w", storedID, err)
	}
	u, err := time.Parse(time.RFC3339Nano, updated)
	if err != nil {
		return fmt.Errorf("exclusive payout blocked by invalid reserved claim update for %q: %w", storedID, err)
	}
	if u.Before(c) {
		return fmt.Errorf("exclusive payout blocked by reserved claim update before creation for %q", storedID)
	}
	return nil
}

// validateReservedPayoutSchedule prevents early payment caused by SQLite's
// millisecond-precision julianday eligibility comparison. Returning an error
// rather than a successful empty poll makes the precision mismatch observable
// without silently skipping another eligible claim.
func validateReservedPayoutSchedule(ctx context.Context, tx *sql.Tx, id string, now time.Time) error {
	var next sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT next_attempt_at FROM requests WHERE id = ? AND status = ?`, id, string(domain.ClaimStatusSending)).Scan(&next); err != nil {
		return fmt.Errorf("inspect reserved payout schedule for %q: %w", id, err)
	}
	if !next.Valid {
		return nil
	}
	scheduled, err := time.Parse(time.RFC3339Nano, next.String)
	if err != nil {
		return fmt.Errorf("invalid reserved payout schedule for %q: %w", id, err)
	}
	if scheduled.After(now) {
		return fmt.Errorf("exclusive payout blocked by premature SQLite schedule selection for claim %q (scheduled=%s)", id, scheduled.Format(time.RFC3339Nano))
	}
	return nil
}
