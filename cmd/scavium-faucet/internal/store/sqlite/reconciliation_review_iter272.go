package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"time"
)

// reviewHistorySnapshot2220 captures exact existing review evidence in the same
// SQLite writer transaction. Counts and MAX(id) cannot detect an AFTER INSERT
// trigger mutating a prior row while preserving its identity and cardinality.
// This snapshot is deliberately read-only and never repairs audit history.
func reviewHistorySnapshot2220(ctx context.Context, tx *sql.Tx) ([][7]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT CAST(id AS TEXT), CAST(observation_id AS TEXT),
   quote(claim_id), quote(tx_hash), quote(fence_generation), quote(decision), quote(recorded_at)
   FROM reconciliation_reviews ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([][7]string, 0)
	for rows.Next() {
		var record [7]string
		if err := rows.Scan(&record[0], &record[1], &record[2], &record[3], &record[4], &record[5], &record[6]); err != nil {
			return nil, err
		}
		result = append(result, record)
	}
	return result, rows.Err()
}

// MarkSendingForManualReview pins an existing, fenced RPC observation to a
// durable, operator-only review record. It does NOT alter payout state,
// resolve journal entries, release nonces, or authorize a rebroadcast.
// Only uncertain observations (no receipt, or insufficient confirmations)
// may be marked. The observation and live sending journal are revalidated
// under the same SQLite write transaction as the insert.
func (s *Store) MarkSendingForManualReview(ctx context.Context, observationID int64, token ReconciliationFence) error {
	// Iter2210: operator entry points must fail closed on absent store/context.
	if s == nil || s.db == nil {
		return errors.New("manual review requires sqlite store")
	}
	if ctx == nil {
		return errors.New("manual review requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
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
	// Iter2220: retain the entire historical evidence, not just row counts.
	historyBefore, err := reviewHistorySnapshot2220(ctx, tx)
	if err != nil {
		return fmt.Errorf("review history before insert: %w", err)
	}
	// Iter2218: a trigger can append a second, unauthorized review while
	// preserving the requested review and its exact proof. Count the entire
	// review inventory under this writer transaction; only one new row is
	// permitted. Never silently commit additional operator decisions.
	var reviewsBefore, previousMaxID int64
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*),COALESCE(MAX(id),0) FROM reconciliation_reviews`).Scan(&reviewsBefore, &previousMaxID); err != nil {
		return fmt.Errorf("review inventory before insert: %w", err)
	}
	// Iter2211: RowsAffected alone is insufficient: AFTER INSERT triggers can
	// delete the inserted review while reporting success. Verify durable proof
	// inside this same write transaction before committing operator state.
	recordedAt := time.Now().UTC().Format(time.RFC3339Nano)
	inserted, err := tx.ExecContext(ctx, `INSERT INTO reconciliation_reviews(observation_id,claim_id,tx_hash,fence_generation,decision,recorded_at) VALUES(?,?,?,?,?,?)`, observationID, claimID, txHash, token.Generation, "manual_review_required", recordedAt)
	if err != nil {
		return fmt.Errorf("record review (already marked or invalid): %w", err)
	}
	insertedCount, err := inserted.RowsAffected()
	if err != nil || insertedCount != 1 {
		return errors.New("manual review insertion was not applied")
	}
	var persisted int
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_reviews WHERE observation_id=? AND claim_id=? AND tx_hash=? AND fence_generation=? AND decision='manual_review_required' AND recorded_at=? AND typeof(observation_id)='integer' AND typeof(claim_id)='text' AND typeof(tx_hash)='text' AND typeof(fence_generation)='integer' AND typeof(decision)='text' AND typeof(recorded_at)='text'`, observationID, claimID, txHash, token.Generation, recordedAt).Scan(&persisted)
	if err != nil || persisted != 1 {
		return errors.New("manual review record did not persist atomically")
	}
	var reviewsAfter int64
	var retainedPrevious int64
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*),SUM(CASE WHEN id<=? THEN 1 ELSE 0 END) FROM reconciliation_reviews`, previousMaxID).Scan(&reviewsAfter, &retainedPrevious); err != nil || reviewsAfter != reviewsBefore+1 || retainedPrevious != reviewsBefore {
		return errors.New("manual review inventory changed outside authorized insertion")
	}
	historyAfter, err := reviewHistorySnapshot2220(ctx, tx)
	if err != nil {
		return fmt.Errorf("review history after insert: %w", err)
	}
	// The new row must have an ID beyond the previous maximum; compare the
	// complete old prefix so in-place changes and swaps fail closed.
	if len(historyAfter) != len(historyBefore)+1 || !reflect.DeepEqual(historyBefore, historyAfter[:len(historyBefore)]) {
		return errors.New("manual review historical evidence changed during insertion")
	}
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}
