package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// inspectReviewJournalIdentity925 checks the complete signed-attempt identity
// set, including rows hidden from ordinary TEXT comparisons by SQLite storage
// classes. It is deliberately read-only and runs in the caller's snapshot.
func inspectReviewJournalIdentity925(ctx context.Context, tx *sql.Tx, claimID string) (int64, error) {
	if claimID == "" {
		return 0, errors.New("empty review journal claim")
	}
	var total, malformed int64
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(CASE
        WHEN typeof(claim_id)!='text' OR typeof(tx_hash)!='text'
        THEN 1 ELSE 0 END),0)
        FROM signed_transaction_attempts WHERE CAST(claim_id AS TEXT)=?`, claimID).Scan(&total, &malformed)
	if err != nil {
		return 0, fmt.Errorf("review signed journal integrity: %w", err)
	}
	if malformed != 0 {
		return 0, errors.New("corrupt signed journal identity")
	}
	return total, nil
}
