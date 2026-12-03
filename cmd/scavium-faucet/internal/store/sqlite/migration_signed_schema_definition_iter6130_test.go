package sqlite

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// A name is not evidence that a recovery trigger still enforces the signed
// payout invariant. An out-of-band replacement with the same name must fail.
func TestMigration6130SignedRecoveryGuardSameNameWrongBodyFailsClosed(t *testing.T) {
	for _, trigger := range []string{
		"trg_signed_journal_versioned_no_replace_096",
		"trg_approval_snapshot_no_replace_097",
		"trg_versioned_signed_claim_no_replace_098",
		"trg_signed_journal_update_replace_collision_099",
		"trg_versioned_claim_update_replace_collision_100",
		"trg_journaled_claim_identity_immutable_101",
	} {
		t.Run(trigger, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "schema.db")
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, "DROP TRIGGER "+trigger); err != nil {
				t.Fatal(err)
			}
			// All six names are valid before-insert triggers against requests. Their
			// no-op body deliberately removes the protected authorization condition.
			fake := fmt.Sprintf("CREATE TRIGGER %s BEFORE INSERT ON requests BEGIN SELECT 1; END", trigger)
			if _, err = s.db.ExecContext(ctx, fake); err != nil {
				t.Fatal(err)
			}
			if err = s.Migrate(ctx); err == nil || !strings.Contains(err.Error(), trigger) {
				t.Errorf("Migrate accepted same-name forged signed guard %s: %v", trigger, err)
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := Open(path)
			if err == nil {
				_ = reopened.Close()
				t.Fatalf("Open accepted forged trigger %s", trigger)
			}
		})
	}
}
