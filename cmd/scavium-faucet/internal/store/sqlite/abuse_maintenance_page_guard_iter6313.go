package sqlite

import (
	"context"
	"database/sql"
	"fmt"
)

// rejectUnreachableAbuseIDs6313 runs in the page transaction. Operator
// preflight is not a guarantee for direct Store API callers and can race with
// later edits. The INTEGER PRIMARY KEY makes this predicate inexpensive.
func rejectUnreachableAbuseIDs6313(ctx context.Context, tx *sql.Tx) error {
	var exists int
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM abuse_signals WHERE id<=0 LIMIT 1)`).Scan(&exists); err != nil {
		return fmt.Errorf("check abuse IP cursor reachability: %w", err)
	}
	if exists != 0 {
		return fmt.Errorf("legacy abuse IP page contains nonpositive IDs unreachable by cursor")
	}
	return nil
}
