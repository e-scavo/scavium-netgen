package sqlite

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// MarkSendingForManualReview pins an existing, fenced RPC observation to a
// durable, operator-only review record. It does NOT alter payout state,
// resolve journal entries, release nonces, or authorize a rebroadcast.
// Only uncertain observations (no receipt, or insufficient confirmations)
// may be marked. The observation and live sending journal are revalidated
// under the same SQLite write transaction as the insert.
func (s *Store) MarkSendingForManualReview(ctx context.Context, observationID int64, token ReconciliationFence) error {
	if observationID <= 0 || token.Generation <= 0 || !validFenceInput(token.Owner, time.Second) {
		return errors.New("invalid review observation or fence")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Acquire writer before inspecting the observation and journal.
	result, err := tx.ExecContext(ctx, `UPDATE reconciliation_fence SET generation=generation WHERE id=1 AND generation=? AND owner=?`, token.Generation, token.Owner)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return errors.New("review fence is no longer held")
	}
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return fmt.Errorf("review fence: %w", err)
	}
	var claimID, txHash, observationOwner, observedAt string
	var generation int64
	var receipt, confirmed, reverted int
	var claimType, hashType, ownerType, observedType, generationType, receiptType, confirmedType, revertedType string
	err = tx.QueryRowContext(ctx, `SELECT claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at,
		typeof(claim_id),typeof(tx_hash),typeof(fence_owner),typeof(observed_at),typeof(fence_generation),typeof(receipt_found),typeof(confirmed),typeof(reverted)
		FROM reconciliation_observations WHERE id=?`, observationID).Scan(&claimID, &txHash, &generation, &observationOwner, &receipt, &confirmed, &reverted, &observedAt,
		&claimType, &hashType, &ownerType, &observedType, &generationType, &receiptType, &confirmedType, &revertedType)
	if err != nil {
		return fmt.Errorf("review observation: %w", err)
	}
	if claimType != "text" || hashType != "text" || ownerType != "text" || observedType != "text" || generationType != "integer" || receiptType != "integer" || confirmedType != "integer" || revertedType != "integer" {
		return errors.New("corrupt observation SQLite storage types")
	}
	observedTime, err := time.Parse(time.RFC3339Nano, observedAt)
	if err != nil || observedTime.Location() != time.UTC || observedTime.Format(time.RFC3339Nano) != observedAt || observedTime.After(time.Now().UTC()) {
		return errors.New("invalid observation timestamp")
	}
	if claimID == "" || txHash == "" || !validFenceInput(observationOwner, time.Second) || observationOwner != token.Owner {
		return errors.New("observation identity or owner mismatch")
	}
	// A newer RPC observation supersedes an older uncertain observation.
	// Never create a durable review based on superseded evidence.
	// Iter919: a BLOB claim_id containing the same bytes must not be hidden
	// from latest-observation checks by SQLite TEXT affinity. A corrupted
	// newer observation invalidates review authority rather than letting an
	// older observation appear current.
	var latestID, malformed int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(id),0), COALESCE(SUM(CASE WHEN typeof(claim_id)!='text' THEN 1 ELSE 0 END),0)
		FROM reconciliation_observations WHERE CAST(claim_id AS TEXT)=?`, claimID).Scan(&latestID, &malformed); err != nil {
		return fmt.Errorf("latest observation: %w", err)
	}
	if malformed != 0 {
		return errors.New("corrupt observation identity blocks manual review")
	}
	if latestID != observationID {
		return errors.New("superseded reconciliation observation")
	}
	if generation != token.Generation || (receipt != 0 && receipt != 1) || (confirmed != 0 && confirmed != 1) || (reverted != 0 && reverted != 1) || confirmed == 1 || reverted == 1 || (receipt == 0 && (confirmed != 0 || reverted != 0)) {
		return errors.New("observation is not an uncertain result of this fence generation")
	}
	// Inspect the physical identity set before the equality join: BLOB
	// claim IDs would otherwise disappear from the journal lookup.
	journalRows, err := inspectReviewJournalIdentity925(ctx, tx, claimID)
	if err != nil {
		return err
	}
	if journalRows != 1 {
		return errors.New("ambiguous review signed journal identity")
	}
	var status, journalHash, resolvedType, requestStatusType string
	err = tx.QueryRowContext(ctx, `SELECT r.status,a.tx_hash,typeof(a.resolved_at),typeof(r.status) FROM requests r JOIN signed_transaction_attempts a ON a.claim_id=r.id WHERE r.id=?`, claimID).Scan(&status, &journalHash, &resolvedType, &requestStatusType)
	if err != nil {
		return fmt.Errorf("review journal: %w", err)
	}
	if requestStatusType != "text" || status != "sending" || journalHash != txHash || resolvedType != "null" {
		return errors.New("review evidence no longer matches unresolved sending")
	}
	var attempts, sendings int
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?`, claimID).Scan(&attempts); err != nil {
		return err
	}
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE status='sending'`).Scan(&sendings); err != nil {
		return err
	}
	if attempts != 1 || sendings != 1 {
		return errors.New("ambiguous review inventory")
	}
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO reconciliation_reviews(observation_id,claim_id,tx_hash,fence_generation,decision,recorded_at) VALUES(?,?,?,?,?,?)`, observationID, claimID, txHash, token.Generation, "manual_review_required", time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("record review (already marked or invalid): %w", err)
	}
	return tx.Commit()
}
