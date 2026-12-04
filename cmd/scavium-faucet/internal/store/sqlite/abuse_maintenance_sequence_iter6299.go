package sqlite

import (
	"context"
	"database/sql"
	"fmt"
)

// verifyAbuseMaintenanceSequence6299 checks the live AUTOINCREMENT high-water
// metadata, not just its column declaration. An operator can delete or
// overwrite sqlite_sequence independently of sqlite_master and thereby
// invalidate the stable ID cursor used by maintenance pages. An untouched
// empty table legitimately has no sequence row, and deleted rows legitimately
// leave a sequence greater than the current max(id).
func (s *Store) verifyAbuseMaintenanceSequence6299(ctx context.Context) error {
	return verifyAbuseSequenceSnapshot6319(ctx, s.db)
}

// sequenceQuery6319 permits the identical high-water invariants to run on
// the preflight DB and on a pinned page transaction. Without this, a direct
// Store caller can skip preflight (or race with an out-of-band edit).
type sequenceQuery6319 interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func verifyAbuseSequenceSnapshot6319(ctx context.Context, q sequenceQuery6319) error {
	var highest int64
	if err := q.QueryRowContext(ctx, `SELECT coalesce(max(id),0) FROM abuse_signals`).Scan(&highest); err != nil {
		return fmt.Errorf("inspect maintenance abuse maximum ID: %w", err)
	}
	// Iter6308: all operator cursors start at ID zero and intentionally
	// scan id>cursor. SQLite allows explicitly inserted zero/negative IDs in
	// AUTOINCREMENT tables. Reject such out-of-band records rather than
	// reporting a completed normalization while silently skipping them.
	var unreachable int
	if err := q.QueryRowContext(ctx, `SELECT count(*) FROM abuse_signals WHERE id<=0`).Scan(&unreachable); err != nil {
		return fmt.Errorf("inspect maintenance abuse nonpositive IDs: %w", err)
	}
	if unreachable != 0 {
		return fmt.Errorf("maintenance abuse contains %d nonpositive IDs unreachable from page cursor", unreachable)
	}
	rows, err := q.QueryContext(ctx, `SELECT name,typeof(name),seq,typeof(seq) FROM sqlite_sequence WHERE lower(CAST(name AS TEXT))='abuse_signals'`)
	if err != nil {
		return fmt.Errorf("inspect maintenance abuse sequence: %w", err)
	}
	count := 0
	for rows.Next() {
		count++
		var seq int64
		var name, nameKind, kind string
		if err := rows.Scan(&name, &nameKind, &seq, &kind); err != nil {
			rows.Close()
			return fmt.Errorf("scan maintenance abuse sequence: %w", err)
		}
		if count > 1 || name != "abuse_signals" || nameKind != "text" || kind != "integer" || seq <= 0 || seq < highest {
			rows.Close()
			return fmt.Errorf("maintenance abuse AUTOINCREMENT sequence has invalid high-water metadata")
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate maintenance abuse sequence: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close maintenance abuse sequence: %w", err)
	}
	if (count == 0 && highest != 0) || count > 1 {
		return fmt.Errorf("maintenance abuse AUTOINCREMENT sequence is absent or ambiguous")
	}
	return nil
}
