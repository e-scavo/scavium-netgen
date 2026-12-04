package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// verifyAckTxChronology6266 rejects physically ambiguous or impossible ACK
// transaction timestamps. Both historical zero-time timestamps and ordinary
// RFC3339Nano with timezone offsets remain valid.
func verifyAckTxChronology6266(ctx context.Context, tx *sql.Tx, claimID string) error {
	var created, updated, createdType, updatedType string
	err := tx.QueryRowContext(ctx, `SELECT created_at,typeof(created_at),updated_at,typeof(updated_at) FROM transactions WHERE request_id=?`, claimID).
		Scan(&created, &createdType, &updated, &updatedType)
	if err != nil {
		return fmt.Errorf("read durable ACK transaction time: %w", err)
	}
	if createdType != "text" || updatedType != "text" {
		return fmt.Errorf("durable ACK transaction timestamps have incompatible storage types")
	}
	createdAt, err := time.Parse(time.RFC3339Nano, created)
	if err != nil {
		return fmt.Errorf("durable ACK invalid transaction created_at: %w", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updated)
	if err != nil {
		return fmt.Errorf("durable ACK invalid transaction updated_at: %w", err)
	}
	// A single clock observation bounds both values consistently.
	now := time.Now()
	if updatedAt.Before(createdAt) || createdAt.After(now) || updatedAt.After(now) {
		return fmt.Errorf("durable ACK transaction timestamps contradict chronology")
	}
	return nil
}
