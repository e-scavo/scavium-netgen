package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// verifyAckClaimChronology6288 validates the request lifecycle on the same
// read snapshot as its signed journal and acknowledged transaction. This is
// deliberately not a cross-row ordering assertion: historical workers may
// have persisted their timestamps independently before crash recovery.
func verifyAckClaimChronology6288(ctx context.Context, tx *sql.Tx, claimID string) error {
	var created, updated, createdType, updatedType string
	if err := tx.QueryRowContext(ctx, `SELECT created_at,typeof(created_at),updated_at,typeof(updated_at) FROM requests WHERE id=?`, claimID).
		Scan(&created, &createdType, &updated, &updatedType); err != nil {
		return fmt.Errorf("read durable ACK claim chronology: %w", err)
	}
	if createdType != "text" || updatedType != "text" {
		return fmt.Errorf("durable ACK claim timestamps have incompatible SQLite storage")
	}
	createdAt, err := time.Parse(time.RFC3339Nano, created)
	if err != nil {
		return fmt.Errorf("durable ACK claim created_at is invalid: %w", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updated)
	if err != nil {
		return fmt.Errorf("durable ACK claim updated_at is invalid: %w", err)
	}
	now := time.Now()
	if updatedAt.Before(createdAt) || createdAt.After(now) || updatedAt.After(now) {
		return fmt.Errorf("durable ACK claim lifecycle timestamps are contradictory")
	}
	return nil
}
