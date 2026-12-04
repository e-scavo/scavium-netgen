package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// A rebuild can preserve the original table columns/defaults and six indexes
// yet add uniqueness/FK enforcement. Those constraints can reject future
// evidence inserts even though the 003 marker still exists.
func TestMigration6241RejectsUnexpectedAbuseConstraints(t *testing.T) {
	for _, tc := range []struct {
		name       string
		foreignKey bool
	}{
		{"unique_evidence", false},
		{"foreign_key_claim", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "constraints.db")
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			if tc.foreignKey {
				var ddl string
				if err := s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='table' AND name='abuse_signals'`).Scan(&ddl); err != nil {
					t.Fatal(err)
				}
				if _, err := s.db.ExecContext(ctx, `DROP TABLE abuse_signals`); err != nil {
					t.Fatal(err)
				}
				ddl = strings.TrimSuffix(ddl, ")") + `, FOREIGN KEY(claim_id) REFERENCES requests(id))`
				if _, err := s.db.ExecContext(ctx, ddl); err != nil {
					t.Fatal(err)
				}
				for _, col := range []string{"kind", "address", "remote_ip", "fingerprint", "claim_id", "created_at"} {
					if _, err := s.db.ExecContext(ctx, `CREATE INDEX idx_abuse_signals_`+col+` ON abuse_signals(`+col+`)`); err != nil {
						t.Fatal(err)
					}
				}
			} else {
				if _, err := s.db.ExecContext(ctx, `CREATE UNIQUE INDEX idx_external_abuse_score ON abuse_signals(kind,remote_ip)`); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := Open(path)
			if err == nil {
				reopened.Close()
				t.Fatalf("Open accepted unexpected constraint: %s", tc.name)
			}
			if err := VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
				t.Fatalf("maintenance accepted unexpected constraint: %s", tc.name)
			}
		})
	}
}

func TestMigration6241AllowsAdditionalNonuniqueAbuseIndex(t *testing.T) {
	path := filepath.Join(t.TempDir(), "allowed.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(`CREATE INDEX idx_abuse_operator_review ON abuse_signals(score,created_at)`); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatalf("Open blocked safe additive index: %v", err)
	}
	defer s.Close()
	if err = VerifyExistingAbuseIPMaintenanceContext(context.Background(), path); err != nil {
		t.Fatalf("maintenance blocked safe additive index: %v", err)
	}
}
