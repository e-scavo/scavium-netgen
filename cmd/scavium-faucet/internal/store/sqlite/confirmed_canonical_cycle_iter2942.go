package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// RunCanonicalAuditCycle2942 performs one bounded page of canonical inspection.
// The cursor is advanced only after the discrepancy batch has been committed;
// after a crash, repeating a page is safe for payment state (although the
// observation count may increase). No payment is reopened or rebroadcast.
// This is an explicit operator cycle, not yet wired to the production ticker.
func (s *Store) RunCanonicalAuditCycle2942(ctx context.Context, rpc confirmationCanonicalReader2937, limit int) (int, error) {
	if s == nil || s.db == nil || rpc == nil || limit < 1 || limit > 1000 {
		return 0, errors.New("invalid canonical audit cycle")
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS canonical_audit_cursor_2942 (id INTEGER PRIMARY KEY CHECK(id=1), claim_id TEXT NOT NULL)`); err != nil {
		return 0, err
	}
	var after string
	err := s.db.QueryRowContext(ctx, `SELECT claim_id FROM canonical_audit_cursor_2942 WHERE id=1`).Scan(&after)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	// Iter3013: a stale or corrupted checkpoint must not silently skip every
	// confirmation. Require the checkpoint to reference an existing proof.
	// Operators can investigate the inconsistency without losing evidence.
	if after != "" {
		var present int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, after).Scan(&present); err != nil {
			return 0, err
		}
		if present != 1 {
			return 0, errors.New("canonical audit cursor references missing confirmation")
		}
	}
	page, err := s.AuditConfirmedCanonicalPage2939(ctx, rpc, after, limit)
	if err != nil {
		return 0, err
	}
	// All network calls are finished before opening the write transaction.
	// A compare-and-swap on the durable cursor prevents concurrent processes
	// from committing the same page or moving the cursor backwards.
	for _, item := range page {
		if item.Status == "rpc_unavailable" {
			return 0, errors.New("canonical audit RPC unavailable; cursor retained")
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO canonical_audit_cursor_2942(id,claim_id) VALUES(1,'')`); err != nil {
		return 0, err
	}
	var current string
	if err = tx.QueryRowContext(ctx, `SELECT claim_id FROM canonical_audit_cursor_2942 WHERE id=1`).Scan(&current); err != nil {
		return 0, err
	}
	if current != after {
		return 0, errors.New("canonical audit cursor changed concurrently; retry")
	}
	// Iter3020: the checkpoint was checked before the network round trip,
	// but a repair can delete it while RPC is in flight. Revalidate under
	// the same write transaction that advances/resets the checkpoint.
	if after != "" {
		var checkpointCount int
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, after).Scan(&checkpointCount); err != nil {
			return 0, err
		}
		if checkpointCount != 1 {
			return 0, errors.New("canonical audit checkpoint confirmation disappeared during RPC inspection; retry")
		}
	}
	// A lease may expire while the RPC is in flight. The former owner must
	// never persist observations after a new owner has taken over, even when
	// the cursor has not moved. Validate ownership inside the same write tx.
	if owner, ok := ctx.Value(canonicalLeaseOwnerContext2950{}).(string); ok {
		var active string
		var expiry int64
		if err = tx.QueryRowContext(ctx, `SELECT owner, expires_unix FROM canonical_audit_lease_2948 WHERE id=1`).Scan(&active, &expiry); err != nil {
			return 0, errors.New("canonical audit lease disappeared during inspection")
		}
		if active != owner || expiry <= time.Now().Unix() {
			return 0, errors.New("canonical audit lease ownership lost; retry")
		}
	}
	if len(page) == 0 {
		if after == "" {
			return 0, nil
		}
		if _, err = tx.ExecContext(ctx, `UPDATE canonical_audit_cursor_2942 SET claim_id='' WHERE id=1`); err != nil {
			return 0, err
		}
		return 0, tx.Commit()
	}
	// Iter3019: the RPC round trip runs outside the write transaction. A
	// concurrent repair/restore can change or remove a confirmation while
	// inspection is in flight. Never persist an alert about a proof different
	// from the exact proof observed by the RPC inspector.
	for _, observed := range page {
		var txHash, blockHash string
		var blockNumber int64
		readErr := tx.QueryRowContext(ctx, `SELECT tx_hash,block_hash,block_number FROM reconciliation_confirmations WHERE claim_id=?`, observed.ClaimID).Scan(&txHash, &blockHash, &blockNumber)
		if errors.Is(readErr, sql.ErrNoRows) {
			return 0, errors.New("canonical audit confirmation disappeared during RPC inspection; retry")
		}
		if readErr != nil {
			return 0, readErr
		}
		if txHash != observed.TxHash || blockHash != observed.RecordedBlockHash || blockNumber != observed.RecordedBlockNumber {
			return 0, errors.New("canonical audit confirmation changed during RPC inspection; retry")
		}
	}
	if err = persistCanonicalAuditTx2943(ctx, tx, page); err != nil {
		return 0, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE canonical_audit_cursor_2942 SET claim_id=? WHERE id=1`, page[len(page)-1].ClaimID); err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return len(page), nil
}
