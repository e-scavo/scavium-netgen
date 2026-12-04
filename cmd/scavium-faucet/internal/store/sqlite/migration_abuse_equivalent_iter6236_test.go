package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// The production drift guard is physical, not a byte-for-byte SQL DDL hash:
// cosmetic index spelling and additional application columns are compatible.
func TestMigration6236ProductionAbuseGuardAcceptsEquivalentLegacySchema(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "equivalent.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `ALTER TABLE abuse_signals ADD COLUMN provenance TEXT`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP INDEX idx_abuse_signals_remote_ip`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE INDEX "idx_abuse_signals_remote_ip" ON "abuse_signals" ("remote_ip" COLLATE BINARY ASC)`); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("compatible, cosmetically different schema rejected: %v", err)
	}
	defer reopened.Close()
	if err := reopened.Ping(ctx); err != nil {
		t.Fatal(err)
	}
}
