package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// The migrations table may retain a declared TEXT PK but change the equality
// semantics for migration names. Maintenance must not operate on a schema
// where different bytewise migration names unexpectedly alias each other.
func TestMaintenance6290RejectsAlteredMigrationKeyCollation(t *testing.T) {
	for _, tc := range []struct{ name, key string }{
		{"nocase", `name TEXT PRIMARY KEY COLLATE NOCASE`},
		{"rtrim", `name TEXT PRIMARY KEY COLLATE RTRIM`},
		{"descending", `name TEXT PRIMARY KEY DESC`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "collation.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			if err := VerifyExistingAbuseIPMaintenanceContext(ctx, path); err != nil {
				t.Fatal(err)
			}
			statements := []string{
				`CREATE TABLE saved_markers AS SELECT name,applied_at FROM schema_migrations`,
				`DROP TABLE schema_migrations`,
				`CREATE TABLE schema_migrations(` + tc.key + `, applied_at TEXT NOT NULL)`,
				`INSERT INTO schema_migrations SELECT name,applied_at FROM saved_markers`,
			}
			for _, statement := range statements {
				if _, err := s.db.ExecContext(ctx, statement); err != nil {
					t.Fatalf("%s: %v", statement, err)
				}
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			if err := VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
				t.Fatal("maintenance accepted altered migration-name equality semantics")
			}
		})
	}
}
