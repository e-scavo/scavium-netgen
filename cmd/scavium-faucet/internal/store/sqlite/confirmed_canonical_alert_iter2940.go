package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// CanonicalAlert2940 is an operator-facing observation, never an instruction
// to reopen a claim or rebroadcast funds. Repeated identical observations
// retain their original first_seen timestamp.
type CanonicalAlert2940 struct {
	ClaimID      string
	TxHash       string
	Status       string
	FirstSeen    string
	LastSeen     string
	Observations int64
	ResolvedAt   string `json:"resolved_at,omitempty"`
}

// PersistCanonicalAudit2940 records only actionable discrepancies. RPC
// unavailability is deliberately excluded: uncertainty is not a chain reorg.
// The caller performs network I/O before entering this SQLite transaction.
func (s *Store) PersistCanonicalAudit2940(ctx context.Context, items []CanonicalConfirmationAudit2937) (err error) {
	if s == nil || s.db == nil {
		return errors.New("canonical alerts require store")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = persistCanonicalAuditTx2943(ctx, tx, items); err != nil {
		return err
	}
	return tx.Commit()
}

// persistCanonicalAuditTx2943 lets a cycle commit its observations and cursor
// atomically. The transaction must be owned and committed by the caller.
func persistCanonicalAuditTx2943(ctx context.Context, tx *sql.Tx, items []CanonicalConfirmationAudit2937) (err error) {
	if _, err = tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS canonical_confirmation_alerts_2940 (
 claim_id TEXT PRIMARY KEY, tx_hash TEXT NOT NULL, status TEXT NOT NULL,
 first_seen TEXT NOT NULL, last_seen TEXT NOT NULL, observations INTEGER NOT NULL CHECK(observations > 0))`); err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	// A single RPC page must contain at most one observation per claim.
	// Reject duplicates before writes: otherwise a malformed page can inflate
	// observation counters or resolve and reopen the same alert in one cycle.
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		if item.ClaimID == "" {
			return errors.New("canonical audit claim ID required")
		}
		if _, exists := seen[item.ClaimID]; exists {
			return fmt.Errorf("duplicate canonical audit claim %q", item.ClaimID)
		}
		seen[item.ClaimID] = struct{}{}
	}
	for _, item := range items {
		switch item.Status {
		case "canonical":
			if err = persistCanonicalResolution2955(ctx, tx, item); err != nil {
				return err
			}
			continue
		case "rpc_unavailable":
			continue
		case "missing_receipt", "orphaned_receipt", "changed_receipt":
		default:
			return fmt.Errorf("unsupported canonical audit status %q", item.Status)
		}
		if item.ClaimID == "" || !validHash2937(item.TxHash) {
			return errors.New("invalid canonical audit identity")
		}
		// Never persist a stale or forged observation against a different durable
		// proof. A missing confirmation must not create a phantom alert.
		var actual, actualBlock string
		var actualHeight int64
		if err = tx.QueryRowContext(ctx, `SELECT tx_hash,block_hash,block_number FROM reconciliation_confirmations WHERE claim_id=?`, item.ClaimID).Scan(&actual, &actualBlock, &actualHeight); err != nil {
			return err
		}
		if actual != item.TxHash || (item.RecordedBlockHash != "" && (actualBlock != item.RecordedBlockHash || actualHeight != item.RecordedBlockNumber)) {
			return fmt.Errorf("canonical audit proof changed for %q", item.ClaimID)
		}
		if err = ensureCanonicalResolutions2955(ctx, tx); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM canonical_alert_resolutions_2955 WHERE claim_id=?`, item.ClaimID); err != nil {
			return err
		}
		res, writeErr := tx.ExecContext(ctx, `INSERT INTO canonical_confirmation_alerts_2940
  (claim_id,tx_hash,status,first_seen,last_seen,observations) VALUES(?,?,?,?,?,1)
  ON CONFLICT(claim_id) DO UPDATE SET status=excluded.status,last_seen=excluded.last_seen,
  observations=canonical_confirmation_alerts_2940.observations+1
  WHERE canonical_confirmation_alerts_2940.tx_hash=excluded.tx_hash`,
			item.ClaimID, item.TxHash, item.Status, now, now)
		if writeErr != nil {
			return writeErr
		}
		// A conflict on claim_id with a different historical tx_hash is
		// intentionally not overwritten. It must not silently succeed:
		// otherwise the caller advances its durable audit cursor without
		// recording a discrepancy for the currently confirmed transaction.
		changed, rowsErr := res.RowsAffected()
		if rowsErr != nil {
			return rowsErr
		}
		if changed != 1 {
			return fmt.Errorf("canonical alert identity conflict for claim %q", item.ClaimID)
		}
	}
	return nil
}

// ListCanonicalAlerts2940 exposes persisted discrepancies without changing
// claim state. The caller can page by claim ID for operator reporting.
func (s *Store) ListCanonicalAlerts2940(ctx context.Context, after string, limit int) ([]CanonicalAlert2940, error) {
	if s == nil || s.db == nil || limit < 1 || limit > 1000 {
		return nil, errors.New("invalid canonical alert query")
	}
	// An operator may query alerts before the first audit has run. Initialize
	// the read-side schema as well, so a fresh installation returns an empty
	// collection rather than a spurious HTTP 500.
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS canonical_confirmation_alerts_2940 (
 claim_id TEXT PRIMARY KEY, tx_hash TEXT NOT NULL, status TEXT NOT NULL,
 first_seen TEXT NOT NULL, last_seen TEXT NOT NULL, observations INTEGER NOT NULL CHECK(observations > 0))`); err != nil {
		return nil, err
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS canonical_alert_resolutions_2955 (claim_id TEXT PRIMARY KEY, tx_hash TEXT NOT NULL, resolved_at TEXT NOT NULL)`); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT a.claim_id,a.tx_hash,a.status,a.first_seen,a.last_seen,a.observations,COALESCE(r.resolved_at,'')
 FROM canonical_confirmation_alerts_2940 a LEFT JOIN canonical_alert_resolutions_2955 r ON a.claim_id=r.claim_id AND a.tx_hash=r.tx_hash WHERE a.claim_id>? ORDER BY a.claim_id LIMIT ?`, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]CanonicalAlert2940, 0)
	for rows.Next() {
		var a CanonicalAlert2940
		if err := rows.Scan(&a.ClaimID, &a.TxHash, &a.Status, &a.FirstSeen, &a.LastSeen, &a.Observations, &a.ResolvedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
