package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net"
	"strings"
)

// LegacyAbuseIPNormalizationPage reports an explicitly requested, bounded
// maintenance page. A cursor can be persisted by an operator between runs;
// it advances across invalid addresses as well as canonical ones.
type LegacyAbuseIPNormalizationPage struct {
	NextID   int64
	Scanned  int
	Updated  int
	Complete bool
}

// NormalizeLegacyAbuseSignalIPs canonicalizes a bounded page of pre-6160
// abuse_signals rows without rewriting schema, changing timestamps or touching
// unrelated anti-abuse records. This is intentionally opt-in: opening a DB or
// processing new requests must never silently mutate its historical evidence.
// A page is atomic. Callers must store NextID only after a successful return,
// and repeat with NextID until Complete. At the maximum-ID boundary a final
// empty page can be needed to establish completion.
func (s *Store) NormalizeLegacyAbuseSignalIPs(ctx context.Context, afterID int64, limit int) (LegacyAbuseIPNormalizationPage, error) {
	return s.NormalizeLegacyAbuseSignalIPsThrough(ctx, afterID, limit, math.MaxInt64)
}

// NormalizeLegacyAbuseSignalIPsThrough applies the preview's fixed high-water
// to the actual write set. Rows inserted after the operator's preview cannot
// silently become part of this bounded run. Other concurrent edits to earlier
// IDs are still possible: an exclusive maintenance window remains necessary.
func (s *Store) NormalizeLegacyAbuseSignalIPsThrough(ctx context.Context, afterID int64, limit int, throughID int64) (page LegacyAbuseIPNormalizationPage, err error) {
	// Iter6255: maintenance is an optional public API, not a startup-only
	// path. Invalid contexts/stores must fail closed rather than panic.
	if s == nil || s.db == nil || ctx == nil {
		return page, errors.New("legacy abuse IP normalization requires store and context")
	}
	// Iter6315: callers must not certify a logically inverted cursor window.
	if afterID > throughID {
		return page, errors.New("legacy abuse IP cursor cannot exceed high-water")
	}
	if afterID < 0 || throughID < 0 {
		return page, errors.New("legacy abuse IP cursor must not be negative")
	}
	if limit < 1 || limit > 512 {
		return page, errors.New("legacy abuse IP page limit must be in [1,512]")
	}
	if err = ctx.Err(); err != nil {
		return page, err
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return page, fmt.Errorf("start legacy abuse IP page: %w", err)
	}
	defer tx.Rollback()
	// Iter6313: direct callers must not silently skip nonpositive IDs.
	// Check inside this exact snapshot before scanning or changing a page.
	if err := rejectUnreachableAbuseIDs6313(ctx, tx); err != nil {
		return page, err
	}
	// Iter6320: enforce live AUTOINCREMENT identity under this page snapshot.
	if err := verifyAbuseSequenceSnapshot6319(ctx, tx); err != nil {
		return page, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT id,remote_ip,typeof(remote_ip),typeof(kind),typeof(score),typeof(created_at) FROM abuse_signals WHERE id>? AND id<=? ORDER BY id ASC LIMIT ?`, afterID, throughID, limit)
	if err != nil {
		return page, fmt.Errorf("scan legacy abuse IP page: %w", err)
	}
	type candidate struct {
		id              int64
		raw, normalized string
	}
	pending := make([]candidate, 0, limit)
	for rows.Next() {
		var id int64
		var raw, storage, kindStorage, scoreStorage, timeStorage string
		if err = rows.Scan(&id, &raw, &storage, &kindStorage, &scoreStorage, &timeStorage); err != nil {
			break
		}
		if rowErr := validateAbuseEvidenceStorage6322(id, kindStorage, scoreStorage, timeStorage); rowErr != nil {
			err = rowErr
			break
		}
		// Iter6270: do not normalize bytes that SQLite stores as BLOB, even
		// if database/sql can turn them into a printable Go string.
		if storage != "text" {
			err = fmt.Errorf("legacy abuse IP at row %d has non-TEXT storage %q", id, storage)
			break
		}
		page.NextID = id
		page.Scanned++
		if normalized, valid := legacyAbuseIPCanonical6196(raw); valid && normalized != raw {
			pending = append(pending, candidate{id, raw, normalized})
		}
	}
	scanErr := rows.Err()
	closeErr := rows.Close()
	if err != nil {
		return LegacyAbuseIPNormalizationPage{}, fmt.Errorf("read legacy abuse IP row: %w", err)
	}
	if scanErr != nil {
		return LegacyAbuseIPNormalizationPage{}, fmt.Errorf("iterate legacy abuse IP page: %w", scanErr)
	}
	if closeErr != nil {
		return LegacyAbuseIPNormalizationPage{}, fmt.Errorf("close legacy abuse IP rows: %w", closeErr)
	}
	// Iter6231: RowsAffected observes only the outer UPDATE. Out-of-band
	// BEFORE/AFTER triggers can mutate evidence (including sibling rows) and
	// still make that UPDATE report one affected row. SQLite total_changes()
	// is connection-local and also accounts for trigger writes. Use the same
	// pinned Tx connection before/after this page and fail closed on any
	// additional mutation; Rollback restores the entire page.
	var changesBefore int64
	if len(pending) > 0 {
		if err := tx.QueryRowContext(ctx, `SELECT total_changes()`).Scan(&changesBefore); err != nil {
			return LegacyAbuseIPNormalizationPage{}, fmt.Errorf("snapshot legacy abuse IP page changes: %w", err)
		}
	}
	for _, item := range pending {
		result, execErr := tx.ExecContext(ctx, `UPDATE abuse_signals SET remote_ip=? WHERE id=? AND remote_ip=?`, item.normalized, item.id, item.raw)
		if execErr != nil {
			return LegacyAbuseIPNormalizationPage{}, fmt.Errorf("canonicalize legacy abuse IP at row %d: %w", item.id, execErr)
		}
		affected, affErr := result.RowsAffected()
		if affErr != nil || affected != 1 {
			return LegacyAbuseIPNormalizationPage{}, fmt.Errorf("legacy abuse IP at row %d unexpectedly changed (affected=%d): %w", item.id, affected, affErr)
		}
		page.Updated++
	}
	if len(pending) > 0 {
		var changesAfter int64
		if err := tx.QueryRowContext(ctx, `SELECT total_changes()`).Scan(&changesAfter); err != nil {
			return LegacyAbuseIPNormalizationPage{}, fmt.Errorf("verify legacy abuse IP page changes: %w", err)
		}
		if changesAfter-changesBefore != int64(len(pending)) {
			return LegacyAbuseIPNormalizationPage{}, fmt.Errorf("legacy abuse IP page wrote unexpected additional evidence (direct=%d total=%d)", len(pending), changesAfter-changesBefore)
		}
	}
	if err = ctx.Err(); err != nil {
		return LegacyAbuseIPNormalizationPage{}, err
	}
	if err = tx.Commit(); err != nil {
		return LegacyAbuseIPNormalizationPage{}, fmt.Errorf("commit legacy abuse IP page: %w", err)
	}
	if page.Scanned == 0 {
		page.NextID = afterID
	}
	page.Complete = page.Scanned < limit || page.NextID >= throughID
	return page, nil
}

// legacyAbuseIPCanonical6196 is shared by the read-only preview and the
// transactional writer so the reported write eligibility cannot drift.
func legacyAbuseIPCanonical6196(raw string) (string, bool) {
	parsed := net.ParseIP(strings.TrimSpace(raw))
	if parsed == nil {
		return "", false
	}
	return parsed.String(), true
}
