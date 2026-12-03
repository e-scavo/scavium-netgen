package sqlite

import (
	"context"
	"database/sql"
)

// A keyed allowlist entry newly inserted by the audited writer must retain
// exactly one audit row for its original creation. The receipt is immutable
// and its state_generation is the inserted row's timestamp.
// A no-op keyed write emits no new audit. When its underlying entry was
// created by an earlier *keyed* insertion, however, that insertion's audit
// must still exist. Legacy entries without an originating keyed receipt keep
// the existing no-op semantics (they may have been inserted unaudited).
func allowlistReceiptAuditCurrent5910(ctx context.Context, tx *sql.Tx, actor, campaignID, address, receiptAt, generation string) (bool, error) {
	if receiptAt == generation {
		return allowlistAuditAt5910(ctx, tx, actor, campaignID, generation)
	}
	// An unchanged-row receipt cannot predate the entry it references.
	receiptTime, err := parseTime(receiptAt)
	if err != nil {
		return false, nil
	}
	generationTime, err := parseTime(generation)
	if err != nil || receiptTime.Before(generationTime) {
		return false, nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT actor FROM admin_allowlist_request_results
  WHERE campaign_id=? AND address=? AND created_at=? AND state_generation=?`, campaignID, address, generation, generation)
	if err != nil {
		return false, err
	}
	originalActors := []string{}
	for rows.Next() {
		var original string
		if err := rows.Scan(&original); err != nil {
			rows.Close()
			return false, err
		}
		originalActors = append(originalActors, original)
		if len(originalActors) > 1 {
			break
		}
	}
	rowErr := rows.Err()
	closeErr := rows.Close()
	if rowErr != nil {
		return false, rowErr
	}
	if closeErr != nil {
		return false, closeErr
	}
	if len(originalActors) == 0 {
		return true, nil
	} // historic unkeyed insertion
	if len(originalActors) != 1 {
		return false, nil
	} // ambiguous origin
	return allowlistAuditAt5910(ctx, tx, originalActors[0], campaignID, generation)
}

func allowlistAuditAt5910(ctx context.Context, tx *sql.Tx, actor, campaignID, at string) (bool, error) {
	var total, matching int
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(CASE WHEN actor=? AND detail='' THEN 1 ELSE 0 END),0)
  FROM admin_audit_logs WHERE action='campaign_allowlist_add' AND target=? AND created_at=?`,
		actor, campaignID, at).Scan(&total, &matching)
	if err != nil {
		return false, err
	}
	return total == 1 && matching == 1, nil
}
