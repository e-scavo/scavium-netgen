package sqlite

import (
	"context"
	"database/sql"
)

// adminReceiptAuditAt5922 requires one and only one original audit event for
// a keyed administrative mutation. Read it through the same SQL transaction
// that checks the durable receipt and the current state. The historical audit
// schema records action, actor, target and detail, not a payload signature.
func adminReceiptAuditAt5922(ctx context.Context, tx *sql.Tx, action, actor, target, detail, receiptAt string) (bool, error) {
	if receiptAt == "" {
		return false, nil
	}
	var total, matching int
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(CASE WHEN actor=? AND detail=? THEN 1 ELSE 0 END), 0)
        FROM admin_audit_logs WHERE action=? AND target=? AND created_at=?`,
		actor, detail, action, target, receiptAt).Scan(&total, &matching)
	if err != nil {
		return false, err
	}
	return total == 1 && matching == 1, nil
}
