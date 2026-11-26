package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// CanonicalAlertSummary2956 exposes operational state without changing payments.
// Active is the count of discrepancies not subsequently observed as canonical.
type CanonicalAlertSummary2956 struct {
	Active   int64 `json:"active"`
	Resolved int64 `json:"resolved"`
	Total    int64 `json:"total"`
}

func ensureCanonicalResolutions2955(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS canonical_alert_resolutions_2955 (
 claim_id TEXT PRIMARY KEY, tx_hash TEXT NOT NULL, resolved_at TEXT NOT NULL)`)
	return err
}

// CanonicalAlertSummary2956 is read-only. A resolution means a subsequent
// successful canonical RPC observation, not blockchain finality or authorization
// to change a confirmed claim.
func (s *Store) CanonicalAlertSummary2956(ctx context.Context) (CanonicalAlertSummary2956, error) {
	var out CanonicalAlertSummary2956
	if s == nil || s.db == nil {
		return out, errors.New("canonical alert summary requires store")
	}
	// Alert table is initialized by the audit writer, not by the read endpoint.
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS canonical_confirmation_alerts_2940 (
 claim_id TEXT PRIMARY KEY, tx_hash TEXT NOT NULL, status TEXT NOT NULL,
 first_seen TEXT NOT NULL, last_seen TEXT NOT NULL, observations INTEGER NOT NULL CHECK(observations > 0))`); err != nil {
		return out, err
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS canonical_alert_resolutions_2955 (
 claim_id TEXT PRIMARY KEY, tx_hash TEXT NOT NULL, resolved_at TEXT NOT NULL)`); err != nil {
		return out, err
	}
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(CASE WHEN r.claim_id IS NULL THEN 1 ELSE 0 END),0)
 FROM canonical_confirmation_alerts_2940 a LEFT JOIN canonical_alert_resolutions_2955 r ON a.claim_id=r.claim_id AND a.tx_hash=r.tx_hash`).Scan(&out.Total, &out.Active)
	out.Resolved = out.Total - out.Active
	return out, err
}

func persistCanonicalResolution2955(ctx context.Context, tx *sql.Tx, item CanonicalConfirmationAudit2937) error {
	if err := ensureCanonicalResolutions2955(ctx, tx); err != nil {
		return err
	}
	var durableHash, durableBlock string
	var durableHeight int64
	err := tx.QueryRowContext(ctx, `SELECT tx_hash,block_hash,block_number FROM reconciliation_confirmations WHERE claim_id=?`, item.ClaimID).Scan(&durableHash, &durableBlock, &durableHeight)
	if err != nil {
		return err
	}
	if durableHash != item.TxHash || !validHash2937(item.TxHash) || (item.RecordedBlockHash != "" && (durableBlock != item.RecordedBlockHash || durableHeight != item.RecordedBlockNumber)) {
		return errors.New("canonical resolution proof mismatch")
	}
	// Do not create a phantom resolution for claims that never had an alert.
	_, err = tx.ExecContext(ctx, `INSERT INTO canonical_alert_resolutions_2955(claim_id,tx_hash,resolved_at)
 SELECT claim_id,tx_hash,? FROM canonical_confirmation_alerts_2940 WHERE claim_id=? AND tx_hash=?
 ON CONFLICT(claim_id) DO NOTHING`, time.Now().UTC().Format(time.RFC3339Nano), item.ClaimID, item.TxHash)
	return err
}
