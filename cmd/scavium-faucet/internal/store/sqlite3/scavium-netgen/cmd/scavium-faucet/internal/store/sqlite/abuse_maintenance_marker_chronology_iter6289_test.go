package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMaintenance6289RejectsImpossibleMarkerDates(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"empty", `UPDATE schema_migrations SET applied_at='' WHERE name=(SELECT min(name) FROM schema_migrations)`},
		{"invalid", `UPDATE schema_migrations SET applied_at='not-a-date' WHERE name=(SELECT min(name) FROM schema_migrations)`},
		{"future", `UPDATE schema_migrations SET applied_at='2999-01-01T00:00:00Z' WHERE name=(SELECT min(name) FROM schema_migrations)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "marker-time.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			if err := VerifyExistingAbuseIPMaintenanceContext(ctx, path); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, tc.mutation); err != nil {
				t.Fatal(err)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			if err := VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
				t.Fatal("maintenance accepted impossible marker date")
			}
		})
	}
}
