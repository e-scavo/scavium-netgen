package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAbuse6164LegacyIPBackfillBoundedAndResumable(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "abuse-history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	ips := []string{"2001:0DB8:0:0:0:0:0:0044", "2001:db8::44", "::ffff:192.0.2.44", "192.0.2.44", "not-an-ip", " 2001:DB8::55 "}
	for _, ip := range ips {
		_, err = s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,address,remote_ip,fingerprint,user_agent,claim_id,reason,score,created_at) VALUES (?,?,?,?,?,?,?,?,?)`, string(domain.AbuseSignalCaptchaFailed), "", ip, "fp-x", "ua", "claim", "legacy", 4, formatTime(now))
		if err != nil {
			t.Fatal(err)
		}
	}
	page1, err := s.NormalizeLegacyAbuseSignalIPs(ctx, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if page1.Scanned != 2 || page1.Updated != 1 || page1.NextID != 2 || page1.Complete {
		t.Fatalf("first page: %+v", page1)
	}
	page2, err := s.NormalizeLegacyAbuseSignalIPs(ctx, page1.NextID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if page2.Scanned != 2 || page2.Updated != 1 || page2.NextID != 4 || page2.Complete {
		t.Fatalf("second page: %+v", page2)
	}
	page3, err := s.NormalizeLegacyAbuseSignalIPs(ctx, page2.NextID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if page3.Scanned != 2 || page3.Updated != 1 || page3.NextID != 6 {
		t.Fatalf("third page: %+v", page3)
	}
	page4, err := s.NormalizeLegacyAbuseSignalIPs(ctx, page3.NextID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if page4.Scanned != 0 || page4.Updated != 0 || page4.NextID != 6 || !page4.Complete {
		t.Fatalf("end page: %+v", page4)
	}
	rows, err := s.ListAbuseSignals(ctx, 20)
	if err != nil {
		t.Fatal(err)
	}
	expected := []string{"2001:db8::44", "2001:db8::44", "192.0.2.44", "192.0.2.44", "not-an-ip", "2001:db8::55"}
	if len(rows) != len(expected) {
		t.Fatalf("rows=%d", len(rows))
	}
	for i, r := range rows {
		if r.RemoteIP != expected[i] || r.Fingerprint != "fp-x" || r.Reason != "legacy" || r.Score != 4 || r.ClaimID != "claim" || !r.CreatedAt.Equal(now) {
			t.Errorf("row %d unexpectedly changed: %+v", i, r)
		}
	}
	filter := domain.AbuseSignalFilter{Kinds: []domain.AbuseSignalKind{domain.AbuseSignalCaptchaFailed}, RemoteIP: "2001:db8::44", Since: now.Add(-time.Hour)}
	if count, err := s.CountRecentAbuseSignals(ctx, filter); err != nil || count != 2 {
		t.Fatalf("canonical legacy count=%d err=%v", count, err)
	}
	filter.RemoteIP = ""
	filter.Fingerprint = "fp-x"
	if count, err := s.CountDistinctRecentAbuseSignalValues(ctx, filter, "remote_ip"); err != nil || count != 4 {
		t.Fatalf("canonical distinct count=%d err=%v", count, err)
	}
	page5, err := s.NormalizeLegacyAbuseSignalIPs(ctx, 0, 10)
	if err != nil || page5.Updated != 0 || !page5.Complete {
		t.Fatalf("idempotence page=%+v err=%v", page5, err)
	}
}

func TestAbuse6164LegacyIPBackfillRollsBackOnTriggerError(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "rollback.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, ip := range []string{"2001:0DB8:0:0:0:0:0:0044", "2001:0DB8:0:0:0:0:0:0055"} {
		if _, err = s.db.ExecContext(ctx, `INSERT INTO abuse_signals (kind,remote_ip,created_at) VALUES ('captcha_failed',?,?)`, ip, formatTime(time.Now().UTC())); err != nil {
			t.Fatal(err)
		}
	}
	_, err = s.db.ExecContext(ctx, `CREATE TRIGGER test_fail_legacy_backfill BEFORE UPDATE OF remote_ip ON abuse_signals WHEN NEW.remote_ip='2001:db8::55' BEGIN SELECT RAISE(ABORT, 'backfill blocked'); END;`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.NormalizeLegacyAbuseSignalIPs(ctx, 0, 10); err == nil || !strings.Contains(err.Error(), "backfill blocked") {
		t.Fatalf("must roll back whole page: %v", err)
	}
	var ip string
	if err = s.db.QueryRowContext(ctx, `SELECT remote_ip FROM abuse_signals WHERE id=1`).Scan(&ip); err != nil {
		t.Fatal(err)
	}
	if ip != "2001:0DB8:0:0:0:0:0:0044" {
		t.Fatalf("first row committed despite aborted page: %s", ip)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER test_fail_legacy_backfill`); err != nil {
		t.Fatal(err)
	}
	if p, err := s.NormalizeLegacyAbuseSignalIPs(ctx, 0, 10); err != nil || p.Updated != 2 {
		t.Fatalf("retry after rollback page=%+v err=%v", p, err)
	}
}

func TestAbuse6164LegacyIPBackfillRejectsUnsafeBoundsAndCancellation(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "bounds.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, tc := range []struct {
		after int64
		limit int
	}{{-1, 1}, {0, 0}, {0, -1}, {0, 513}} {
		if _, err := s.NormalizeLegacyAbuseSignalIPs(context.Background(), tc.after, tc.limit); err == nil {
			t.Errorf("accepted bounds %+v", tc)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.NormalizeLegacyAbuseSignalIPs(ctx, 0, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled operation: %v", err)
	}
}
