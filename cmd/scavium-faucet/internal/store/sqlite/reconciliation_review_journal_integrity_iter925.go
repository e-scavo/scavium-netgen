package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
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
        OR length(tx_hash)!=66 OR substr(tx_hash,1,2) NOT IN ('0x','0X')
        OR substr(tx_hash,3) GLOB '*[^0-9a-fA-F]*'
        OR typeof(signed_tx)!='blob' OR length(signed_tx)=0
        OR typeof(nonce)!='integer' OR nonce<0
        OR typeof(chain_id)!='integer' OR chain_id<=0
        OR typeof(sender_address)!='text' OR length(sender_address)!=42
        OR substr(sender_address,1,2) NOT IN ('0x','0X')
        OR substr(sender_address,3) GLOB '*[^0-9a-fA-F]*'
        OR lower(sender_address)='0x0000000000000000000000000000000000000000'
        OR typeof(prepared_at)!='text' OR length(prepared_at)<20
        OR substr(prepared_at,-1)!='Z'
        OR prepared_at GLOB '*[^0-9TZ:.-]*'
        OR (resolved_at IS NOT NULL AND (typeof(resolved_at)!='text'
        OR length(resolved_at)<20 OR substr(resolved_at,-1)!='Z'
        OR resolved_at GLOB '*[^0-9TZ:.-]*'))
        THEN 1 ELSE 0 END),0)
        FROM signed_transaction_attempts WHERE CAST(claim_id AS TEXT)=?`, claimID).Scan(&total, &malformed)
	if err != nil {
		return 0, fmt.Errorf("review signed journal integrity: %w", err)
	}
	if malformed != 0 {
		return 0, errors.New("corrupt signed journal identity")
	}
	// SQLite type and shape checks cannot establish calendar validity or UTC
	// canonicality. Validate the stored text in Go inside the same snapshot.
	rows, err := tx.QueryContext(ctx, `SELECT prepared_at, resolved_at FROM signed_transaction_attempts WHERE CAST(claim_id AS TEXT)=?`, claimID)
	if err != nil {
		return 0, fmt.Errorf("review signed journal timestamps: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var prepared string
		var resolved sql.NullString
		if err := rows.Scan(&prepared, &resolved); err != nil {
			return 0, fmt.Errorf("review signed journal timestamp scan: %w", err)
		}
		preparedTime, ok := canonicalReviewJournalTime934(prepared)
		if !ok {
			return 0, errors.New("corrupt signed journal prepared timestamp")
		}
		if resolved.Valid {
			resolvedTime, ok := canonicalReviewJournalTime934(resolved.String)
			if !ok || resolvedTime.Before(preparedTime) {
				return 0, errors.New("corrupt signed journal resolution chronology")
			}
		}
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("review signed journal timestamp rows: %w", err)
	}
	return total, nil
}

func canonicalReviewJournalTime934(value string) (time.Time, bool) {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	return parsed, err == nil && parsed.Year() >= 2000 && parsed.Location() == time.UTC && parsed.Format(time.RFC3339Nano) == value
}
