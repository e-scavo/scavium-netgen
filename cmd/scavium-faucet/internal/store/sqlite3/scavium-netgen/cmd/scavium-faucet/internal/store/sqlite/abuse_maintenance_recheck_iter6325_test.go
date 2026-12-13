package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// A preflight is not a permanent guarantee: a separate SQLite handle can
// mutate sqlite_sequence before the first maintenance page. Revalidate it
// inside the operation, then permit a new run after the metadata is restored.
// This is a two-connection synthetic check, not a sustained multiprocess race.
func TestMaintenance6325RechecksSequenceAfterSeparateHandleChanges(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "two-handles.db")
	owner, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	const old = "2001:0DB8:0:0:0:0:0:0099"
	if _, err := owner.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,score,created_at) VALUES('captcha_failed',?,2,'2026-01-01T00:00:00Z')`, old); err != nil {
		t.Fatal(err)
	}
	reader, err := OpenAbuseIPPreview(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	writer, err := OpenAbuseIPMaintenance(path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := owner.db.ExecContext(ctx, `UPDATE sqlite_sequence SET seq=0 WHERE name='abuse_signals'`); err != nil {
		t.Fatal(err)
	}
	if p, err := reader.PreviewLegacyAbuseSignalIPsThrough(ctx, 0, 10, 1); err == nil {
		t.Errorf("readonly handle accepted stale preflight: %+v", p)
	}
	if p, err := writer.NormalizeLegacyAbuseSignalIPsThrough(ctx, 0, 10, 1); err == nil {
		t.Errorf("writer accepted stale preflight: %+v", p)
	}
	var got string
	if err := owner.db.QueryRowContext(ctx, `SELECT remote_ip FROM abuse_signals WHERE id=1`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != old {
		t.Fatalf("evidence changed before recovery: %q", got)
	}
	if _, err := owner.db.ExecContext(ctx, `UPDATE sqlite_sequence SET seq=1 WHERE name='abuse_signals'`); err != nil {
		t.Fatal(err)
	}
	if p, err := reader.PreviewLegacyAbuseSignalIPsThrough(ctx, 0, 10, 1); err != nil || p.WouldUpdate != 1 {
		t.Fatalf("recovered preview: %+v %v", p, err)
	}
	if p, err := writer.NormalizeLegacyAbuseSignalIPsThrough(ctx, 0, 10, 1); err != nil || p.Updated != 1 {
		t.Fatalf("recovered backfill: %+v %v", p, err)
	}
}
