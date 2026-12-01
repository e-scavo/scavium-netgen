package sqlite

import (
	"context"
	"database/sql"
	"fmt"
)

// disableTokenCascadeAndAudit5067 is the common transactional transition for
// ordinary token disable. Callers must check authority in the same transaction
// before invoking it; keyed callers append their durable receipt before commit.
// This centralizes the monotonic version, enabled->disabled CAS, dependent
// campaign cascade and audit, so keyed and unkeyed paths cannot drift.
func (s *Store) disableTokenCascadeAndAudit5067(ctx context.Context, tx *sql.Tx, id, actor string) (string, error) {
	at, err := s.monotonicTokenCascadeDisable4506(ctx, tx, id)
	if err != nil {
		return "", err
	}
	result, err := tx.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=0, updated_at=? WHERE id=? AND enabled=1`, at, id)
	if err != nil {
		return "", err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return "", err
	}
	if count != 1 {
		return "", ErrNotFound
	}
	campaigns, err := tx.ExecContext(ctx, `UPDATE campaigns SET enabled=0, updated_at=? WHERE token_id=? AND enabled=1`, at, id)
	if err != nil {
		return "", fmt.Errorf("disable dependent campaigns: %w", err)
	}
	disabled, err := campaigns.RowsAffected()
	if err != nil {
		return "", err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, "token_disable", actor, id, fmt.Sprintf("dependent_campaigns_disabled=%d", disabled), at)
	if err != nil {
		return "", fmt.Errorf("token disable audit: %w", err)
	}
	return at, nil
}
