package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// A maintenance binary must not write through an unknown later schema
// version, even if all of its own embedded markers are still present.
func TestMaintenance6276UnknownSchemaMarkerBlocksMaintenance(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "future-schema.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err != nil {
		t.Fatalf("valid schema rejected: %v", err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO schema_migrations(name,applied_at) VALUES ('999_future_change.sql','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
		t.Fatal("maintenance certified unknown future migration")
	}
	writer, err := OpenAbuseIPMaintenanceContext(ctx, path)
	if err == nil {
		writer.Close()
		t.Fatal("maintenance writer opened unknown schema")
	}
	reader, err := OpenAbuseIPPreviewContext(ctx, path)
	if err == nil {
		reader.Close()
		t.Fatal("maintenance preview opened unknown schema")
	}
}
