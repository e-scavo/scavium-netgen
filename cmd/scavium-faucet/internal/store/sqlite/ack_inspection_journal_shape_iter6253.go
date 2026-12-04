package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// verifyAckJournalShape6253 prevents database/sql's permissive conversions
// (TEXT to int64, BLOB to string/[]byte) from certifying corrupt evidence.
// This check shares the inspection snapshot and covers pending as well as
// resolved attempts. It is not a blockchain receipt/finality assertion.
func verifyAckJournalShape6253(ctx context.Context, tx *sql.Tx, claimID string) error {
	var payloadType, nonceType, chainType, senderType, preparedType, prepared string
	if err := tx.QueryRowContext(ctx, `SELECT typeof(signed_tx),typeof(nonce),typeof(chain_id),
        typeof(sender_address),typeof(prepared_at),prepared_at
        FROM signed_transaction_attempts WHERE claim_id=?`, claimID).
		Scan(&payloadType, &nonceType, &chainType, &senderType, &preparedType, &prepared); err != nil {
		return fmt.Errorf("read signed journal storage for ACK: %w", err)
	}
	if payloadType != "blob" || nonceType != "integer" || chainType != "integer" ||
		senderType != "text" || preparedType != "text" {
		return fmt.Errorf("signed journal storage is incompatible with durable ACK inspection")
	}
	instant, err := time.Parse(time.RFC3339Nano, prepared)
	if err != nil || instant.After(time.Now()) {
		return fmt.Errorf("signed journal has invalid or future preparation time")
	}
	return nil
}
