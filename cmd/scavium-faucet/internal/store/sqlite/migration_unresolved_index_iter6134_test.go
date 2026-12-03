package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// The unique partial index enforces at most one unresolved signed payout
// across processes. Migration markers and an index name alone are insufficient.
func TestMigration6134SignedAttemptUniqueIndexMissingOrWeakFailsClosed(t *testing.T) {
	for _, tc := range []struct{ name, replacement string }{
		{"dropped", ""},
		{"nonunique-same-name", `CREATE INDEX idx_signed_attempts_single_unresolved ON signed_transaction_attempts(resolved_at)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "idx.db")
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, `DROP INDEX idx_signed_attempts_single_unresolved`); err != nil {
				t.Fatal(err)
			}
			if tc.replacement != "" {
				if _, err = s.db.ExecContext(ctx, tc.replacement); err != nil {
					t.Fatal(err)
				}
			}
			if err = s.Migrate(ctx); err == nil || !strings.Contains(err.Error(), "idx_signed_attempts_single_unresolved") {
				t.Errorf("Migrate accepted invalid signed-attempt index: %v", err)
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := Open(path)
			if err == nil {
				_ = reopened.Close()
				t.Fatal("Open accepted missing/weak unresolved signed index")
			}
		})
	}
}
