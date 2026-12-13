package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// The IP column is only one part of an abuse evidence record. The maintenance
// writer must not silently rewrite an event whose sibling evidence is stored
// as a different SQLite class than the schema's physical contract.
func TestMaintenance6321PageRejectsCorruptSiblingEvidence(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"kind_blob", `UPDATE abuse_signals SET kind=CAST(kind AS BLOB) WHERE id=1`},
		{"score_blob", `UPDATE abuse_signals SET score=CAST(score AS BLOB) WHERE id=1`},
		{"time_blob", `UPDATE abuse_signals SET created_at=CAST(created_at AS BLOB) WHERE id=1`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "rows.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			const old = "2001:0DB8:0:0:0:0:0:0007"
			if _, err := s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,score,created_at) VALUES('captcha_failed',?,4,'2026-01-01T00:00:00Z')`, old); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, tc.mutation); err != nil {
				t.Fatal(err)
			}
			if p, err := s.PreviewLegacyAbuseSignalIPsThrough(ctx, 0, 50, 1); err == nil {
				t.Errorf("preview certified invalid sibling evidence: %+v", p)
			}
			if p, err := s.NormalizeLegacyAbuseSignalIPsThrough(ctx, 0, 50, 1); err == nil {
				t.Errorf("backfill changed invalid sibling evidence: %+v", p)
			}
			var got string
			if err := s.db.QueryRowContext(ctx, `SELECT remote_ip FROM abuse_signals WHERE id=1`).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != old {
				t.Fatalf("IP changed despite corrupted sibling evidence: %q", got)
			}
		})
	}
}

func TestMaintenance6321PageAcceptsOrdinarySiblingEvidence(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "ok.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,score,created_at) VALUES('captcha_failed','::ffff:192.0.2.7',0,'2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	p, err := s.PreviewLegacyAbuseSignalIPsThrough(ctx, 0, 50, 1)
	if err != nil || p.WouldUpdate != 1 {
		t.Fatalf("legitimate preview: %+v %v", p, err)
	}
	changed, err := s.NormalizeLegacyAbuseSignalIPsThrough(ctx, 0, 50, 1)
	if err != nil || changed.Updated != 1 {
		t.Fatalf("legitimate apply: %+v %v", changed, err)
	}
}
