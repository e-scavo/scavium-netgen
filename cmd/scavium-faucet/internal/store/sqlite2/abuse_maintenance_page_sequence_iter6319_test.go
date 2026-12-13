package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// A caller can use the exported paging methods without running the CLI
// preflight, or the database can be changed after the CLI preflight.
func TestMaintenance6319DirectPagesRejectSequenceDrift(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"deleted", `DELETE FROM sqlite_sequence WHERE name='abuse_signals'`},
		{"reset", `UPDATE sqlite_sequence SET seq=0 WHERE name='abuse_signals'`},
		{"ambiguous", `INSERT INTO sqlite_sequence(name,seq) VALUES('ABUSE_SIGNALS',900)`},
		{"blob", `UPDATE sqlite_sequence SET seq=CAST('900' AS BLOB) WHERE name='abuse_signals'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "maintenance.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			const old = "2001:0DB8:0:0:0:0:0:0011"
			if _, err := s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,created_at) VALUES('captcha_failed',?,'2026-01-01T00:00:00Z')`, old); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, tc.mutation); err != nil {
				t.Fatal(err)
			}
			if p, err := s.PreviewLegacyAbuseSignalIPsThrough(ctx, 0, 20, 1); err == nil {
				t.Errorf("preview certified corrupted sequence: %+v", p)
			}
			if p, err := s.NormalizeLegacyAbuseSignalIPsThrough(ctx, 0, 20, 1); err == nil {
				t.Errorf("backfill changed corrupted sequence: %+v", p)
			}
			var got string
			if err := s.db.QueryRowContext(ctx, `SELECT remote_ip FROM abuse_signals WHERE id=1`).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != old {
				t.Fatalf("page mutated IP after invalid sequence: %q", got)
			}
		})
	}
}

func TestMaintenance6319HighWaterRejectsUnreachableRows(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "highwater.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO abuse_signals(id,kind,remote_ip,created_at) VALUES(-1,'captcha_failed','::1','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if high, err := s.LegacyAbuseSignalIPHighWater6207(ctx); err == nil {
		t.Errorf("high-water certified unreachable ID with result %d", high)
	}
}

func TestMaintenance6319DirectPagesAcceptRetainedSequenceAfterDelete(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "retained.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,created_at) VALUES('captcha_failed','::1','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM abuse_signals`); err != nil {
		t.Fatal(err)
	}
	if high, err := s.LegacyAbuseSignalIPHighWater6207(ctx); err != nil || high != 0 {
		t.Fatalf("valid high-water: %d %v", high, err)
	}
	if _, err := s.PreviewLegacyAbuseSignalIPsThrough(ctx, 0, 20, 1); err != nil {
		t.Fatalf("valid preview: %v", err)
	}
	if _, err := s.NormalizeLegacyAbuseSignalIPsThrough(ctx, 0, 20, 1); err != nil {
		t.Fatalf("valid page: %v", err)
	}
}
