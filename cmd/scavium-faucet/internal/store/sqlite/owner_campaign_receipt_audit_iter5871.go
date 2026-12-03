package sqlite

import (
	"context"
	"database/sql"
	"time"
)

// A keyed owner campaign receipt is only a durable success proof while its
// audit evidence exists in the same SQLite database. An unchanged CAS update
// is an intentional exception: it creates a receipt, but neither a mutation
// nor a new audit, and its receipt timestamp is strictly newer than the
// campaign version. Preserve that historical contract without treating a
// missing audit for an actual state transition as a successful retry.
func ownerCampaignReceiptAuditCurrent5871(ctx context.Context, tx *sql.Tx, action, actor, target, receiptAt string, resultUpdatedAt time.Time) (bool, error) {
	receiptTime, err := parseTime(receiptAt)
	if err != nil || formatTime(receiptTime) != receiptAt {
		return false, nil
	}
	if action == "campaign_update" && receiptTime.After(resultUpdatedAt) {
		// A no-op CAS update returns the existing campaign and writes only
		// a receipt. It must still be backed by the single ORIGINAL mutation
		// audit for the persisted version (create or earlier update). Merely
		// advancing receipt.created_at must not let an audited update whose
		// audit was deleted masquerade as an unaudited no-op.
		var total, matching int
		err = tx.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(CASE WHEN detail='owner_authorized' THEN 1 ELSE 0 END),0)
			FROM admin_audit_logs WHERE action IN ('campaign_create','campaign_update') AND target=? AND created_at=?`, target, formatTime(resultUpdatedAt)).Scan(&total, &matching)
		if err != nil {
			return false, err
		}
		return total == 1 && matching == 1, nil
	}
	if !receiptTime.Equal(resultUpdatedAt) {
		return false, nil
	}
	var total, matching int
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(CASE WHEN actor=? AND detail='owner_authorized' THEN 1 ELSE 0 END),0)
        FROM admin_audit_logs WHERE action=? AND target=? AND created_at=?`, actor, action, target, receiptAt).Scan(&total, &matching)
	if err != nil {
		return false, err
	}
	return total == 1 && matching == 1, nil
}
