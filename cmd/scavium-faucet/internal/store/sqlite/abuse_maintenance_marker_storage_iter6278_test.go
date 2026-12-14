package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// Marker names and timestamps must actually be TEXT: a BLOB with identical
// printable bytes can be silently converted by database/sql and mistaken for
// a valid applied migration.
func TestMaintenance6278RejectsBinaryMigrationMarkers(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"name_blob", `UPDATE schema_migrations SET name=CAST(name AS BLOB) WHERE name=(SELECT min(name) FROM schema_migrations)`},
		{"timestamp_blob", `UPDATE schema_migrations SET applied_at=CAST(applied_at AS BLOB) WHERE name=(SELECT min(name) FROM schema_migrations)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "marker-type.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, tc.mutation); err != nil {
				t.Fatal(err)
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
				t.Fatal("maintenance accepted binary migration marker")
			}
		})
	}
}
