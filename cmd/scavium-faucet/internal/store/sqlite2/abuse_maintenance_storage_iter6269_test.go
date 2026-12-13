package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// A BLOB holding a printable IP is not ordinary TEXT evidence. The preview
// must not silently classify it as a valid string, and the backfill must
// not rewrite its physical storage class under cover of IP normalization.
func TestAbuse6269MaintenanceRejectsNonTextIPStorage(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "abuse-storage.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := formatTime(time.Now().UTC())
	raw := "2001:0DB8:0:0:0:0:0:0044"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,created_at) VALUES ('captcha_failed',?,?)`, raw, now); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,created_at) VALUES ('captcha_failed',CAST(? AS BLOB),?)`, raw, now); err != nil {
		t.Fatal(err)
	}
	if page, e := s.PreviewLegacyAbuseSignalIPs(ctx, 0, 10); e == nil {
		t.Errorf("preview classified BLOB IP as text: %+v", page)
	}
	if page, e := s.NormalizeLegacyAbuseSignalIPs(ctx, 0, 10); e == nil {
		t.Errorf("backfill rewrote BLOB IP: %+v", page)
	}
	for _, id := range []int{1, 2} {
		var typ, got string
		if err = s.db.QueryRowContext(ctx, `SELECT typeof(remote_ip),CAST(remote_ip AS TEXT) FROM abuse_signals WHERE id=?`, id).Scan(&typ, &got); err != nil {
			t.Fatal(err)
		}
		wantType := "text"
		if id == 2 {
			wantType = "blob"
		}
		if typ != wantType || got != raw {
			t.Fatalf("partial backfill id=%d storage=%q value=%q", id, typ, got)
		}
	}
}
