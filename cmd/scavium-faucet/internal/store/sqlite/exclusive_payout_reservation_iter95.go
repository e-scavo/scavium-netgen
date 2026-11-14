package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// DequeueOneForPayout atomically reserves at most one claim across all SQLite
// connections sharing this database. Unlike the legacy batch dequeue, this
// method refuses a second reservation while ANY claim is already sending.
// The worker uses this path to avoid nonce races between independent processes.
func (s *Store) DequeueOneForPayout(ctx context.Context) ([]domain.Claim, error) {
	now := formatTime(time.Now().UTC())
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin exclusive payout reservation: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck
	// A single conditional UPDATE makes the sending-state predicate part of the
	// write itself; competing writers cannot both successfully reserve a claim.
	var reservedID string
	err = tx.QueryRowContext(ctx, `
 UPDATE requests SET status = ?, updated_at = ?
 WHERE id = (
   SELECT id FROM requests WHERE status = ?
     AND (next_attempt_at IS NULL OR julianday(next_attempt_at) <= julianday(?))
   ORDER BY created_at ASC, id ASC LIMIT 1
 ) AND status = ?
 AND NOT EXISTS (SELECT 1 FROM requests WHERE status = ?)
 AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts WHERE resolved_at IS NULL)
 RETURNING id
 `, string(domain.ClaimStatusSending), now, string(domain.ClaimStatusQueued), now,
		string(domain.ClaimStatusQueued), string(domain.ClaimStatusSending)).Scan(&reservedID)
	if errors.Is(err, sql.ErrNoRows) {
		var pending string
		err = tx.QueryRowContext(ctx, `SELECT claim_id FROM signed_transaction_attempts WHERE resolved_at IS NULL LIMIT 1`).Scan(&pending)
		if err == nil {
			return nil, fmt.Errorf("exclusive payout blocked by %w: claim %s", ErrUnresolvedSignedTransaction, pending)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("inspect payout journal: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reserve exclusive payout: %w", err)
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
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return claims, nil
}
