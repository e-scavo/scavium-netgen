package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// Public paging APIs must fail closed even if an internal caller skips the
// operator preflight and invokes preview/backfill directly on a Store.
func TestMaintenance6312DirectPagingRejectsUnreachableRows(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "page.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.db.ExecContext(ctx, `INSERT INTO abuse_signals(id,kind,remote_ip,created_at) VALUES (0,'captcha_failed','2001:0DB8:0:0:0:0:0:0044','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,created_at) VALUES ('captcha_failed','2001:0DB8:0:0:0:0:0:0055','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if p, e := s.PreviewLegacyAbuseSignalIPsThrough(ctx, 0, 20, 100); e == nil {
		t.Errorf("direct preview certified incomplete IDs: %+v", p)
	}
	if p, e := s.NormalizeLegacyAbuseSignalIPsThrough(ctx, 0, 20, 100); e == nil {
		t.Errorf("direct backfill skipped nonpositive IDs: %+v", p)
	}
	var ip string
	if err = s.db.QueryRowContext(ctx, `SELECT remote_ip FROM abuse_signals WHERE id>0 LIMIT 1`).Scan(&ip); err != nil {
		t.Fatal(err)
	}
	if ip != "2001:0DB8:0:0:0:0:0:0055" {
		t.Fatalf("backfill wrote despite precheck failure: %s", ip)
	}
}
