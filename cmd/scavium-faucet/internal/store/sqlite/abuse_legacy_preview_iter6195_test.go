package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestLegacy6195PreviewMatchesExactlyWhatBackfillWillUpdate(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "matching-evidence.db")
	writer, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	originals := []string{"192.0.2.44", "::ffff:192.0.2.44", "2001:0DB8:0:0:0:0:0:0044", "2001:db8::44", "  2001:db8::44 ", "not_an_ip", "", "2001:db8:::bad"}
	for _, raw := range originals {
		if _, err := writer.db.ExecContext(ctx, `INSERT INTO abuse_signals (kind,remote_ip,created_at) VALUES ('captcha_failed',?,?)`, raw, formatTime(time.Now().UTC())); err != nil {
			t.Fatal(err)
		}
	}
	preview, err := OpenAbuseIPPreview(path)
	if err != nil {
		t.Fatal(err)
	}
	defer preview.Close()
	if _, err = preview.db.ExecContext(ctx, `UPDATE abuse_signals SET remote_ip='invalid' WHERE id=1`); err == nil {
		t.Fatal("preview writer was not read-only")
	}
	plan, err := preview.PreviewLegacyAbuseSignalIPs(ctx, 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Scanned != len(originals) || plan.WouldUpdate != 3 || plan.Invalid != 3 || plan.AlreadyCanonical != 2 || !plan.Complete {
		t.Fatalf("unexpected preview classification %+v", plan)
	}
	actual, err := writer.NormalizeLegacyAbuseSignalIPs(ctx, 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if actual.Updated != plan.WouldUpdate || actual.Scanned != plan.Scanned || actual.NextID != plan.NextID {
		t.Fatalf("preview %+v != write %+v", plan, actual)
	}
	planAfter, err := preview.PreviewLegacyAbuseSignalIPs(ctx, 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if planAfter.WouldUpdate != 0 || planAfter.Invalid != plan.Invalid {
		t.Fatalf("unexpected post-backfill preview %+v", planAfter)
	}
}
