package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"

	"scavium-netgen/cmd/scavium-faucet/migrations"
)

// A reconciliation action is one-shot per (review, action) even for external
// SQL writers. A migration marker alone does not guarantee its unique index
// was not dropped, renamed or silently replaced by a non-unique one.
func (s *Store) verifyReconciliationActionIndex6157(ctx context.Context) error {
	const name = "uq_reconciliation_review_actions_once"
	var installed string
	if err := s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='index' AND name=?`, name).Scan(&installed); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("reconciliation schema missing required index %s", name)
		}
		return fmt.Errorf("inspect reconciliation index %s: %w", name, err)
	}
	embedded, err := fs.ReadFile(migrations.FS, "018_reconciliation_action_uniqueness.sql")
	if err != nil {
		return fmt.Errorf("read reconciliation index %s: %w", name, err)
	}
	want, err := migrationDDLTokens6132(string(embedded))
	if err != nil {
		return fmt.Errorf("parse embedded reconciliation index %s: %w", name, err)
	}
	got, err := migrationDDLTokens6132(installed)
	if err != nil {
		return fmt.Errorf("parse installed reconciliation index %s: %w", name, err)
	}
	if len(want) < 7 || want[0] != "CREATE" || want[1] != "UNIQUE" || want[2] != "INDEX" ||
		want[3] != "IF" || want[4] != "NOT" || want[5] != "EXISTS" {
		return fmt.Errorf("embedded reconciliation index %s has unexpected SQL", name)
	}
	// SQLite persists CREATE INDEX without IF NOT EXISTS.
	want = append(append([]string{}, want[:3]...), want[6:]...)
	if len(got) != len(want) {
		return fmt.Errorf("reconciliation index definition mismatch %s", name)
	}
	for i := range want {
		if got[i] != want[i] {
			return fmt.Errorf("reconciliation index definition mismatch %s", name)
		}
	}
	return nil
}
