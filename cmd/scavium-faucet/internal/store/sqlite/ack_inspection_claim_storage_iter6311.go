package sqlite

import (
	"context"
	"database/sql"
	"fmt"
)

// verifyAckClaimStorage6311 preserves the physical contract of the request
// while inspecting an ACK under the SAME SQLite read snapshot. SQLite scans
// would otherwise coerce numeric and BLOB values into Go strings, masking
// out-of-band edits to the destination and promised amount.
func verifyAckClaimStorage6311(ctx context.Context, tx *sql.Tx, claimID string) error {
	var addressKind, amountKind string
	if err := tx.QueryRowContext(ctx,
		`SELECT typeof(address),typeof(amount_wei) FROM requests WHERE id=?`, claimID).
		Scan(&addressKind, &amountKind); err != nil {
		return fmt.Errorf("inspect durable ACK request storage: %w", err)
	}
	if addressKind != "text" || amountKind != "text" {
		return fmt.Errorf("durable ACK request address or amount has invalid SQLite storage")
	}
	return nil
}
