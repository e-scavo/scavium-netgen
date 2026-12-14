package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// Marker values alone cannot establish that schema_migrations retained the
// physical PK table used by the migrator. A view or PK-less clone can return
// exactly the same inventory while breaking future migration serialization.
func TestMaintenance6282RejectsReplacedMigrationInventory(t *testing.T) {
	for _, tc := range []struct{ name, rebuilt string }{
		{"view", `CREATE VIEW schema_migrations AS SELECT name,applied_at FROM saved_markers`},
		{"missing_primary_key", `CREATE TABLE schema_migrations AS SELECT name,applied_at FROM saved_markers`},
		{"wrong_name_type", `CREATE TABLE schema_migrations(name BLOB PRIMARY KEY, applied_at TEXT NOT NULL); INSERT INTO schema_migrations SELECT name,applied_at FROM saved_markers`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "marker-ddl.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err != nil {
				t.Fatal(err)
			}
			for _, stmt := range []string{
				`CREATE TABLE saved_markers AS SELECT name,applied_at FROM schema_migrations`,
				`DROP TABLE schema_migrations`, tc.rebuilt,
			} {
				if _, err = s.db.ExecContext(ctx, stmt); err != nil {
					t.Fatal(err)
				}
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
				t.Fatalf("maintenance accepted substituted marker inventory %s", tc.name)
			}
		})
	}
}
