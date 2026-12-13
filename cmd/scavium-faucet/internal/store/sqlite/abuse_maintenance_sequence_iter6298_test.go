package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// AUTOINCREMENT in sqlite_master alone does not prove that the sequence
// backing IDs and resumption cursors remains valid after out-of-band edits.
func TestMaintenance6298RejectsSequenceCounterDrift(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"removed", `DELETE FROM sqlite_sequence WHERE name='abuse_signals'`},
		{"zero", `UPDATE sqlite_sequence SET seq=0 WHERE name='abuse_signals'`},
		{"negative", `UPDATE sqlite_sequence SET seq=-1 WHERE name='abuse_signals'`},
		{"text", `UPDATE sqlite_sequence SET seq='2' WHERE name='abuse_signals'`},
		{"blob", `UPDATE sqlite_sequence SET seq=CAST('2' AS BLOB) WHERE name='abuse_signals'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "abuse6298.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err != nil {
				t.Fatalf("fresh baseline: %v", err)
			}
			if _, err = s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,created_at) VALUES ('ip','2026-01-01T00:00:00Z')`); err != nil {
				t.Fatal(err)
			}
			if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err != nil {
				t.Fatalf("insert baseline: %v", err)
			}
			if _, err = s.db.ExecContext(ctx, tc.sql); err != nil {
				t.Fatal(err)
			}
			if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
				t.Fatal("accepted broken abuse row-ID sequence")
			}
		})
	}
}

func TestMaintenance6298AcceptsLegitimateDeletedRowHighWater(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "abuse6298-good.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,created_at) VALUES ('ip','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `DELETE FROM abuse_signals`); err != nil {
		t.Fatal(err)
	}
	if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err != nil {
		t.Fatalf("legitimate retained high water: %v", err)
	}
}

// SQLite table identifiers compare case-insensitively. A shadow sequence
// name is ambiguous even for a newly created, still-empty target table.
func TestMaintenance6300RejectsAmbiguousSequenceName(t *testing.T) {
	for _, name := range []string{"ABUSE_SIGNALS", "Abuse_Signals"} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "abuse6300.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err != nil {
				t.Fatalf("fresh baseline: %v", err)
			}
			if _, err = s.db.ExecContext(ctx, `INSERT INTO sqlite_sequence(name,seq) VALUES(?,9)`, name); err != nil {
				t.Fatal(err)
			}
			if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
				t.Fatal("accepted ambiguous shadow AUTOINCREMENT sequence")
			}
		})
	}
}

func TestMaintenance6300RejectsDuplicateSequenceRows(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "abuse6300-dupe.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,created_at) VALUES('ip','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO sqlite_sequence(name,seq) VALUES('abuse_signals',42)`); err != nil {
		t.Fatal(err)
	}
	if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
		t.Fatal("accepted duplicate sqlite_sequence owner")
	}
}
