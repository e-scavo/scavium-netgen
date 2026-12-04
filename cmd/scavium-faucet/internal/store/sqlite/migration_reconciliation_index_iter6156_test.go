package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestMigration6156ReconciliationIdempotencyIndexDriftRejected(t *testing.T) {
	for _, tc := range []struct{ name, replacement string }{
		{"missing", ""},
		{"same-name-nonunique", `CREATE INDEX uq_reconciliation_review_actions_once ON reconciliation_review_actions(review_id,action)`},
		{"different-unique-columns", `CREATE UNIQUE INDEX uq_reconciliation_review_actions_once ON reconciliation_review_actions(action,review_id)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := Open(filepath.Join(t.TempDir(), "index.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if _, err = s.db.ExecContext(ctx, `DROP INDEX uq_reconciliation_review_actions_once`); err != nil {
				t.Fatal(err)
			}
			if tc.replacement != "" {
				if _, err = s.db.ExecContext(ctx, tc.replacement); err != nil {
					t.Fatal(err)
				}
			}
			if err = s.Migrate(ctx); err == nil || !strings.Contains(err.Error(), "uq_reconciliation_review_actions_once") {
				t.Errorf("drift in reconciliation uniqueness accepted: %v", err)
			}
		})
	}
}
