package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestLegacy6216ApplyHonorsPreviewHighWaterAndResumes(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "bounded-apply.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for i := 0; i < 2; i++ {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,created_at) VALUES('captcha_failed','::ffff:192.0.2.44','2026-12-01T00:00:00Z')`); err != nil {
			t.Fatal(err)
		}
	}
	high, err := s.LegacyAbuseSignalIPHighWater6207(ctx)
	if err != nil || high != 2 {
		t.Fatalf("high=%d: %v", high, err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,created_at) VALUES('captcha_failed','::ffff:192.0.2.45','2026-12-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	one, err := s.NormalizeLegacyAbuseSignalIPsThrough(ctx, 0, 1, high)
	if err != nil || one.Updated != 1 || one.NextID != 1 || one.Complete {
		t.Fatalf("one %+v: %v", one, err)
	}
	two, err := s.NormalizeLegacyAbuseSignalIPsThrough(ctx, one.NextID, 1, high)
	if err != nil || two.Updated != 1 || two.NextID != high || !two.Complete {
		t.Fatalf("two %+v: %v", two, err)
	}
	done, err := s.NormalizeLegacyAbuseSignalIPsThrough(ctx, two.NextID, 1, high)
	if err != nil || done.Updated != 0 || !done.Complete || done.NextID != high {
		t.Fatalf("done %+v: %v", done, err)
	}
	var latest string
	if err := s.db.QueryRowContext(ctx, `SELECT remote_ip FROM abuse_signals WHERE id=3`).Scan(&latest); err != nil || latest != "::ffff:192.0.2.45" {
		t.Fatalf("late row changed: %q, %v", latest, err)
	}
	if _, err := s.NormalizeLegacyAbuseSignalIPsThrough(ctx, 0, 1, -1); err == nil {
		t.Fatal("negative through-id accepted")
	}
}
