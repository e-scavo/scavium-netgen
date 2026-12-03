package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// A schema_migrations marker by itself is not evidence that the broadcast
// recovery barriers still exist. Fail closed on accidental out-of-band DDL.
func TestMigration6116MissingSignedRecoveryFenceIsNotSilentlyAccepted(t *testing.T) {
	for _, trigger := range []string{
		"trg_signed_journal_versioned_no_replace_096",
		"trg_approval_snapshot_no_replace_097",
		"trg_versioned_signed_claim_no_replace_098",
		"trg_signed_journal_update_replace_collision_099",
		"trg_versioned_claim_update_replace_collision_100",
		"trg_journaled_claim_identity_immutable_101",
	} {
		t.Run(trigger, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "drift.db")
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			// Every marker remains committed; the specific defensive trigger
			// is removed as it could be by erroneous external maintenance.
			if _, err := s.db.ExecContext(context.Background(), `DROP TRIGGER `+trigger); err != nil {
				t.Fatal(err)
			}
			if err := s.Migrate(context.Background()); err == nil || !strings.Contains(err.Error(), trigger) {
				t.Fatalf("missing signed recovery trigger %q was silently accepted: %v", trigger, err)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := Open(path)
			if err == nil {
				_ = reopened.Close()
				t.Fatalf("Open accepted missing signed fence %q", trigger)
			}
		})
	}
}
