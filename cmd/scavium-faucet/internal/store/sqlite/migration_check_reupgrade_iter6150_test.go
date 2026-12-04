package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// A partially restored migration ledger must be recoverable without
// silently changing an already valid column's CHECK shape. This exercises
// real embedded ADD COLUMN migrations rather than artificial fixtures.
func TestMigration6150LegacyCHECKColumnsReplayMissingMarkersWithoutRewritingSchema(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "reapply.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	originals := map[string]string{}
	for _, table := range []string{"requests", "claim_approval_policy_snapshots_3300"} {
		var ddl string
		if err = s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&ddl); err != nil {
			t.Fatal(err)
		}
		originals[table] = ddl
	}
	names := []string{
		"020_signed_payout_reservation_version.sql",
		"038_claim_approval_policy_decision_context.sql",
		"039_claim_approval_policy_enforcement_branches.sql",
		"040_claim_approval_policy_usage_at_approval.sql",
		"041_claim_approval_policy_counted_statuses.sql",
	}
	for _, name := range names {
		if _, err = s.db.ExecContext(ctx, `DELETE FROM schema_migrations WHERE name=?`, name); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("genuine legacy columns did not repair: %v", err)
	}
	defer reopened.Close()
	for _, name := range names {
		var count int
		if err = reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name=?`, name).Scan(&count); err != nil || count != 1 {
			t.Fatalf("marker %s count=%d error=%v", name, count, err)
		}
	}
	for table, before := range originals {
		var after string
		if err = reopened.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&after); err != nil {
			t.Fatal(err)
		}
		if after != before {
			t.Errorf("replaying CHECK migration rewrote existing table %s", table)
		}
	}
}
