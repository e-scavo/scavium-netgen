package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
)

// LegacyAbuseIPPreviewPage classifies one read-only page of historical IP
// evidence. It does not expose raw client IPs in maintenance output.
// Invalid includes blank/non-IP values that normalization deliberately leaves
// untouched; WouldUpdate counts only valid IPs with noncanonical spelling.
type LegacyAbuseIPPreviewPage struct {
	NextID           int64
	Scanned          int
	WouldUpdate      int
	AlreadyCanonical int
	Invalid          int
	Complete         bool
}

// PreviewLegacyAbuseSignalIPs reports the exact normalizer's eligibility rule
// without changing SQLite rows. Each page is a separate read-only transaction;
// for an exact multi-page snapshot, operators must quiesce writers externally.
func (s *Store) PreviewLegacyAbuseSignalIPs(ctx context.Context, afterID int64, limit int) (LegacyAbuseIPPreviewPage, error) {
	return s.PreviewLegacyAbuseSignalIPsThrough(ctx, afterID, limit, math.MaxInt64)
}

// LegacyAbuseSignalIPHighWater6207 captures the highest row ID at invocation
// start. Passing it to the bounded preview excludes new rows appended during
// the same multi-page run. It is not a full database snapshot: updates/deletes
// to existing IDs still require the operator's exclusive maintenance window.
func (s *Store) LegacyAbuseSignalIPHighWater6207(ctx context.Context) (int64, error) {
	if s == nil || s.db == nil || ctx == nil {
		return 0, errors.New("legacy abuse IP high-water requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	// Iter6320: the cursor must be derived from a snapshot whose physical
	// sequence is valid; otherwise a negative ID can be reported as a
	// successful high-water and permanently omitted by a page cursor.
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return 0, fmt.Errorf("begin legacy abuse IP high-water: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck
	if err := verifyAbuseSequenceSnapshot6319(ctx, tx); err != nil {
		return 0, fmt.Errorf("validate legacy abuse IP high-water: %w", err)
	}
	var high int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(id),0) FROM abuse_signals`).Scan(&high); err != nil {
		return 0, fmt.Errorf("read legacy abuse IP high-water: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("finish legacy abuse IP high-water: %w", err)
	}
	return high, nil
}

// PreviewLegacyAbuseSignalIPsThrough bounds the cursor to a fixed high-water
// row ID captured before paging begins; it does not mutate historical data.
func (s *Store) PreviewLegacyAbuseSignalIPsThrough(ctx context.Context, afterID int64, limit int, throughID int64) (page LegacyAbuseIPPreviewPage, err error) {
	if s == nil || s.db == nil || ctx == nil {
		return page, errors.New("legacy abuse IP preview requires store and context")
	}
	// Iter6315: callers must not certify a logically inverted cursor window.
	if afterID > throughID {
		return page, errors.New("legacy abuse IP cursor cannot exceed high-water")
	}
	if afterID < 0 || throughID < 0 {
		return page, errors.New("legacy abuse IP cursor and high-water must not be negative")
	}
	if limit < 1 || limit > 512 {
		return page, errors.New("legacy abuse IP page limit must be in [1,512]")
	}
	if err := ctx.Err(); err != nil {
		return page, err
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return page, fmt.Errorf("begin legacy abuse IP preview: %w", err)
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
		return LegacyAbuseIPPreviewPage{}, fmt.Errorf("query legacy abuse IP preview: %w", err)
	}
	for rows.Next() {
		var id int64
		var raw, storage, kindStorage, scoreStorage, timeStorage string
		if err := rows.Scan(&id, &raw, &storage, &kindStorage, &scoreStorage, &timeStorage); err != nil {
			rows.Close()
			return LegacyAbuseIPPreviewPage{}, fmt.Errorf("scan legacy abuse IP preview: %w", err)
		}
		if rowErr := validateAbuseEvidenceStorage6322(id, kindStorage, scoreStorage, timeStorage); rowErr != nil {
			rows.Close()
			return LegacyAbuseIPPreviewPage{}, rowErr
		}
		// Iter6270: SQLite may return BLOB bytes as a Go string. A read-only
		// preview must not certify that binary historical evidence is an IP.
		if storage != "text" {
			rows.Close()
			return LegacyAbuseIPPreviewPage{}, fmt.Errorf("legacy abuse IP at row %d has non-TEXT storage %q", id, storage)
		}
		page.NextID = id
		page.Scanned++
		canonical, valid := legacyAbuseIPCanonical6196(raw)
		switch {
		case !valid:
			page.Invalid++
		case canonical != raw:
			page.WouldUpdate++
		default:
			page.AlreadyCanonical++
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return LegacyAbuseIPPreviewPage{}, fmt.Errorf("iterate legacy abuse IP preview: %w", err)
	}
	if err := rows.Close(); err != nil {
		return LegacyAbuseIPPreviewPage{}, fmt.Errorf("close legacy abuse IP preview: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return LegacyAbuseIPPreviewPage{}, err
	}
	if err := tx.Commit(); err != nil {
		return LegacyAbuseIPPreviewPage{}, fmt.Errorf("finish legacy abuse IP preview: %w", err)
	}
	if page.Scanned == 0 {
		page.NextID = afterID
	}
	page.Complete = page.Scanned < limit || page.NextID >= throughID
	return page, nil
}
