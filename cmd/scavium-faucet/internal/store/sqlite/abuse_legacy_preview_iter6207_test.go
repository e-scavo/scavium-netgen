package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestLegacy6207BoundedPreviewStopsAtSnapshotAndHandlesEmpty(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "bounded.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	high, err := s.LegacyAbuseSignalIPHighWater6207(ctx)
	if err != nil || high != 0 {
		t.Fatalf("empty high=%d err=%v", high, err)
	}
	page, err := s.PreviewLegacyAbuseSignalIPsThrough(ctx, 0, 1, high)
	if err != nil || !page.Complete || page.Scanned != 0 {
		t.Fatalf("empty page %+v err=%v", page, err)
	}
	for _, ip := range []string{"::ffff:192.0.2.1", "::ffff:192.0.2.2"} {
		if _, err = s.db.ExecContext(ctx, `INSERT INTO abuse_signals (kind,remote_ip,created_at) VALUES ('captcha_failed',?,'2026-12-01T00:00:00Z')`, ip); err != nil {
			t.Fatal(err)
		}
	}
	high, err = s.LegacyAbuseSignalIPHighWater6207(ctx)
	if err != nil || high != 2 {
		t.Fatalf("high=%d err=%v", high, err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO abuse_signals (kind,remote_ip,created_at) VALUES ('captcha_failed','192.0.2.3','2026-12-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	first, err := s.PreviewLegacyAbuseSignalIPsThrough(ctx, 0, 1, high)
	if err != nil || first.Scanned != 1 || first.Complete {
		t.Fatalf("first %+v err=%v", first, err)
	}
	last, err := s.PreviewLegacyAbuseSignalIPsThrough(ctx, first.NextID, 1, high)
	if err != nil || last.Scanned != 1 || last.NextID != 2 || !last.Complete {
		t.Fatalf("last %+v err=%v", last, err)
	}
	if _, err := s.PreviewLegacyAbuseSignalIPsThrough(ctx, 0, 1, -1); err == nil {
		t.Fatal("negative bound accepted")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.LegacyAbuseSignalIPHighWater6207(canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled highwater: %v", err)
	}
}
