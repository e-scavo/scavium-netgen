package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestLegacy6189PreviewAccountsWithoutChangingEvidence(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "legacy-preview.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ips := []string{"2001:0DB8:0:0:0:0:0:0044", "2001:db8::44", "not-an-ip", "::ffff:192.0.2.44", " 2001:db8::55 "}
	for _, ip := range ips {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO abuse_signals (kind,remote_ip,created_at) VALUES ('captcha_failed',?,?)`, ip, formatTime(time.Now().UTC())); err != nil {
			t.Fatal(err)
		}
	}
	first, err := s.PreviewLegacyAbuseSignalIPs(ctx, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if first.Scanned != 2 || first.WouldUpdate != 1 || first.AlreadyCanonical != 1 || first.Invalid != 0 || first.NextID != 2 || first.Complete {
		t.Fatalf("first page %+v", first)
	}
	second, err := s.PreviewLegacyAbuseSignalIPs(ctx, first.NextID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if second.Scanned != 2 || second.WouldUpdate != 1 || second.Invalid != 1 || second.NextID != 4 || second.Complete {
		t.Fatalf("second page %+v", second)
	}
	third, err := s.PreviewLegacyAbuseSignalIPs(ctx, second.NextID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if third.Scanned != 1 || third.WouldUpdate != 1 || third.NextID != 5 || !third.Complete {
		t.Fatalf("third page %+v", third)
	}
	for i, original := range ips {
		var actual string
		if err := s.db.QueryRowContext(ctx, `SELECT remote_ip FROM abuse_signals WHERE id=?`, i+1).Scan(&actual); err != nil {
			t.Fatal(err)
		}
		if actual != original {
			t.Fatalf("preview modified id=%d raw=%q actual=%q", i+1, original, actual)
		}
	}
	if _, err := s.PreviewLegacyAbuseSignalIPs(ctx, -1, 2); err == nil {
		t.Fatal("negative cursor accepted")
	}
	if _, err := s.PreviewLegacyAbuseSignalIPs(ctx, 0, 513); err == nil {
		t.Fatal("unbounded page accepted")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.PreviewLegacyAbuseSignalIPs(canceled, 0, 2); err == nil {
		t.Fatal("cancellation ignored")
	}
}
