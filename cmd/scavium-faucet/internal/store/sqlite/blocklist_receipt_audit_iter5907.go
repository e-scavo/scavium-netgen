package sqlite

import (
	"context"
	"database/sql"
)

// A durable administrative replay is only a success while the original audit
// event remains unique and intact. Check this in the receipt's read transaction.
// The legacy blocklist audit records the key type, rather than the IP itself;
// the immutable receipt supplies the original key/payload binding.
func blocklistReceiptAuditCurrent5907(ctx context.Context, tx *sql.Tx, operation, actor, keyType, receiptAt string) (bool, error) {
	var total, matching int
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(CASE WHEN actor=? AND detail=? THEN 1 ELSE 0 END),0)
  FROM admin_audit_logs WHERE action=? AND target='blocklist' AND created_at=?`,
		actor, keyType, operation, receiptAt).Scan(&total, &matching)
	if err != nil {
		return false, err
	}
	return total == 1 && matching == 1, nil
}
