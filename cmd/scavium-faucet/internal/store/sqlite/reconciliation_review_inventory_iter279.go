package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ManualReviewRecord is an operator-facing, read-only projection. It never
// authorizes a state transition, nonce reuse, or a transaction rebroadcast.
type ManualReviewRecord struct {
	ID                int64
	ObservationID     int64
	ClaimID           string
	TxHash            string
	FenceGeneration   int64
	Decision          string
	RecordedAt        time.Time
	ObservationAt     time.Time
	ReceiptFound      bool
	Confirmed         bool
	Reverted          bool
	CurrentStatus     string
	JournalUnresolved bool
	EvidenceCurrent   bool
}

// ListManualReviews returns a bounded, deterministic page of durable review
// decisions. The entire page is read in one SQLite transaction. A review can
// remain in history after its underlying payout has changed; EvidenceCurrent
// must not be interpreted as permission to mutate or rebroadcast anything.
func (s *Store) ListManualReviews(ctx context.Context, afterID int64, limit int) ([]ManualReviewRecord, error) {
	// Iter2215: a missing store/context must not panic during operator triage.
	if s == nil || s.db == nil || ctx == nil {
		return nil, errors.New("manual review inventory requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if afterID < 0 || limit < 1 || limit > 100 {
		return nil, errors.New("invalid manual review page")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// Iteration 287: the ordinary inner join would silently hide a review
	// whose referenced observation had been deleted or corrupted. Inspect
	// the exact bounded page first, in this same read snapshot, and fail
	// closed rather than returning an incomplete audit history.
	var missing int64
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM (
     SELECT id,observation_id FROM reconciliation_reviews
     WHERE id>? ORDER BY id LIMIT ?
    ) page LEFT JOIN reconciliation_observations o ON o.id=page.observation_id
    WHERE o.id IS NULL OR typeof(page.id)!='integer' OR typeof(page.observation_id)!='integer'
      OR typeof(o.id)!='integer'`, afterID, limit).Scan(&missing)
	if err != nil {
		return nil, fmt.Errorf("review page integrity: %w", err)
	}
	if missing != 0 {
		return nil, errors.New("manual review references missing observation")
	}
	rows, err := tx.QueryContext(ctx, `SELECT v.id,v.observation_id,v.claim_id,v.tx_hash,v.fence_generation,v.decision,v.recorded_at,
 o.observed_at,o.receipt_found,o.confirmed,o.reverted,
 o.claim_id,o.tx_hash,o.fence_generation,o.fence_owner,
 r.status,typeof(r.status),
 (SELECT COUNT(*) FROM signed_transaction_attempts WHERE CAST(claim_id AS TEXT)=v.claim_id),
 (SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=v.claim_id ORDER BY rowid LIMIT 1),
 (SELECT typeof(resolved_at) FROM signed_transaction_attempts WHERE claim_id=v.claim_id ORDER BY rowid LIMIT 1),
 typeof(v.claim_id),typeof(v.tx_hash),typeof(v.fence_generation),typeof(v.decision),typeof(v.recorded_at),
 typeof(o.observed_at),typeof(o.receipt_found),typeof(o.confirmed),typeof(o.reverted),
 typeof(o.claim_id),typeof(o.tx_hash),typeof(o.fence_generation),typeof(o.fence_owner),
 (SELECT MAX(id) FROM reconciliation_observations WHERE CAST(claim_id AS TEXT)=v.claim_id),
 (SELECT COUNT(*) FROM reconciliation_observations WHERE CAST(claim_id AS TEXT)=v.claim_id AND typeof(claim_id)!='text'),
 typeof(v.id),typeof(v.observation_id),typeof(o.id),
 (SELECT typeof(tx_hash) FROM signed_transaction_attempts WHERE claim_id=v.claim_id ORDER BY rowid LIMIT 1),
 (SELECT typeof(claim_id) FROM signed_transaction_attempts WHERE claim_id=v.claim_id ORDER BY rowid LIMIT 1),
 (SELECT COUNT(*) FROM signed_transaction_attempts WHERE CAST(claim_id AS TEXT)=v.claim_id AND
 (typeof(claim_id)!='text' OR typeof(tx_hash)!='text'
 OR length(tx_hash)!=66 OR substr(tx_hash,1,2) NOT IN ('0x','0X')
 OR substr(tx_hash,3) GLOB '*[^0-9a-fA-F]*' OR
  typeof(signed_tx)!='blob' OR length(signed_tx)=0 OR
  typeof(nonce)!='integer' OR nonce<0 OR
  typeof(chain_id)!='integer' OR chain_id<=0 OR
  typeof(sender_address)!='text' OR length(sender_address)!=42 OR
  substr(sender_address,1,2) NOT IN ('0x','0X') OR
  substr(sender_address,3) GLOB '*[^0-9a-fA-F]*' OR
  lower(sender_address)='0x0000000000000000000000000000000000000000' OR
  typeof(prepared_at)!='text' OR length(prepared_at)<20 OR
  substr(prepared_at,-1)!='Z' OR prepared_at GLOB '*[^0-9TZ:.-]*' OR
  (resolved_at IS NOT NULL AND (typeof(resolved_at)!='text' OR length(resolved_at)<20 OR
  substr(resolved_at,-1)!='Z' OR resolved_at GLOB '*[^0-9TZ:.-]*'))))
 FROM reconciliation_reviews v
 JOIN reconciliation_observations o ON o.id=v.observation_id
 LEFT JOIN requests r ON r.id=v.claim_id
 WHERE v.id>? ORDER BY v.id LIMIT ?`, afterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]ManualReviewRecord, 0, limit)
	for rows.Next() {
		var rec ManualReviewRecord
		var recorded, observed string
		var receipt, confirmed, reverted int64
		var status, requestStatusType, journalHash, resolvedType sql.NullString
		var attempts int64
		var observationClaim, observationHash, observationOwner string
		var observationGeneration int64
		var types [13]string
		var identityTypes [3]string
		var journalHashType, journalClaimType sql.NullString
		var latest, malformed, malformedJournal int64
		if err := rows.Scan(&rec.ID, &rec.ObservationID, &rec.ClaimID, &rec.TxHash, &rec.FenceGeneration, &rec.Decision, &recorded,
			&observed, &receipt, &confirmed, &reverted,
			&observationClaim, &observationHash, &observationGeneration, &observationOwner,
			&status, &requestStatusType, &attempts, &journalHash, &resolvedType,
			&types[0], &types[1], &types[2], &types[3], &types[4], &types[5], &types[6], &types[7], &types[8], &types[9], &types[10], &types[11], &types[12], &latest, &malformed, &identityTypes[0], &identityTypes[1], &identityTypes[2], &journalHashType, &journalClaimType, &malformedJournal); err != nil {
			return nil, fmt.Errorf("manual review scan: %w", err)
		}
		expected := [13]string{"text", "text", "integer", "text", "text", "text", "integer", "integer", "integer", "text", "text", "integer", "text"}
		if !status.Valid || !requestStatusType.Valid || requestStatusType.String != "text" || malformed != 0 || malformedJournal != 0 || identityTypes != [3]string{"integer", "integer", "integer"} || types != expected || observationClaim != rec.ClaimID || observationHash != rec.TxHash || observationGeneration != rec.FenceGeneration || observationOwner == "" || attempts < 0 || rec.ID <= 0 || rec.ObservationID <= 0 || rec.ClaimID == "" || rec.TxHash == "" || rec.FenceGeneration <= 0 || rec.Decision != "manual_review_required" || receipt < 0 || receipt > 1 || confirmed < 0 || confirmed > 1 || reverted < 0 || reverted > 1 || confirmed == 1 || reverted == 1 || (receipt == 0 && (confirmed != 0 || reverted != 0)) {
			return nil, errors.New("corrupt manual review evidence")
		}
		rec.RecordedAt, err = time.Parse(time.RFC3339Nano, recorded)
		if err != nil || rec.RecordedAt.Format(time.RFC3339Nano) != recorded || rec.RecordedAt.Location() != time.UTC {
			return nil, errors.New("invalid or noncanonical review time")
		}
		rec.ObservationAt, err = time.Parse(time.RFC3339Nano, observed)
		if err != nil || rec.ObservationAt.Format(time.RFC3339Nano) != observed || rec.ObservationAt.Location() != time.UTC || rec.ObservationAt.After(rec.RecordedAt) || rec.RecordedAt.After(time.Now().UTC()) {
			return nil, errors.New("invalid review chronology")
		}
		rec.ReceiptFound, rec.Confirmed, rec.Reverted = receipt == 1, confirmed == 1, reverted == 1
		if status.Valid {
			rec.CurrentStatus = status.String
		}
		// An out-of-band writer may change the physical type of a signed
		// journal identity. Never project such a row as valid recovery evidence.
		if attempts > 0 && (!journalHashType.Valid || journalHashType.String != "text" || !journalClaimType.Valid || journalClaimType.String != "text") {
			return nil, errors.New("corrupt manual review signed journal identity")
		}
		rec.JournalUnresolved = attempts == 1 && status.Valid && status.String == "sending" && journalHash.Valid && journalHash.String == rec.TxHash && resolvedType.Valid && resolvedType.String == "null"
		rec.EvidenceCurrent = rec.JournalUnresolved && latest == rec.ObservationID
		result = append(result, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	// Check every journal referenced by the bounded page after closing the
	// result cursor; nested queries during rows.Next can deadlock on SQLite.
	seen := make(map[string]struct{}, len(result))
	for _, review := range result {
		if _, exists := seen[review.ClaimID]; exists {
			continue
		}
		seen[review.ClaimID] = struct{}{}
		if _, err := inspectReviewJournalIdentity925(ctx, tx, review.ClaimID); err != nil {
			return nil, fmt.Errorf("manual review journal chronology: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return result, nil
}
