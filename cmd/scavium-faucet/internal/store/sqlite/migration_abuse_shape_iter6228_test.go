package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// Even if an external rebuild recreates all six named indexes, a migration
// marker alone does not ensure the monotone identity or evidence column shape.
func TestMigration6228ProductionOpenRejectsRebuiltAbuseTableShape(t *testing.T) {
	for _, tc := range []struct{ name, idDef, ipDef string }{
		{"recyclable_identity", "id INTEGER PRIMARY KEY", "remote_ip TEXT NOT NULL DEFAULT ''"},
		{"nullable_ip", "id INTEGER PRIMARY KEY AUTOINCREMENT", "remote_ip TEXT DEFAULT ''"},
		{"wrong_ip_type", "id INTEGER PRIMARY KEY AUTOINCREMENT", "remote_ip BLOB NOT NULL DEFAULT ''"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "schema.db")
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if _, err := s.db.ExecContext(ctx, `DROP TABLE abuse_signals`); err != nil {
				t.Fatal(err)
			}
			statement := `CREATE TABLE abuse_signals (` + tc.idDef + `,kind TEXT NOT NULL,address TEXT NOT NULL DEFAULT '',` + tc.ipDef + `,fingerprint TEXT NOT NULL DEFAULT '',user_agent TEXT NOT NULL DEFAULT '',claim_id TEXT NOT NULL DEFAULT '',reason TEXT NOT NULL DEFAULT '',score INTEGER NOT NULL DEFAULT 0,created_at TEXT NOT NULL)`
			if _, err := s.db.ExecContext(ctx, statement); err != nil {
				t.Fatal(err)
			}
			for _, col := range []string{"kind", "address", "remote_ip", "fingerprint", "claim_id", "created_at"} {
				statement = `CREATE INDEX idx_abuse_signals_` + col + ` ON abuse_signals(` + col + `)`
				if _, err := s.db.ExecContext(ctx, statement); err != nil {
					t.Fatal(err)
				}
			}
			reloaded, err := Open(path)
			if err == nil {
				reloaded.Close()
				t.Fatal("production Open accepted re-created incompatible abuse evidence table")
			}
		})
	}
}
