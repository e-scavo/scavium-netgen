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
	return s.disableTokenCascadeWithAction5348(ctx, tx, id, actor, "token_disable", "")
}

// disableTokenCascadeWithAction5348 shares the canonical token/campaign CAS,
// monotonic version and audit transaction for ordinary and separately approved
// extraordinary revocations. No caller may omit the audit.
func (s *Store) disableTokenCascadeWithAction5348(ctx context.Context, tx *sql.Tx, id, actor, action, evidence string) (string, error) {
	if action != "token_disable" && action != "token_disable_extraordinary" {
		return "", fmt.Errorf("invalid token disable audit action")
	}
	if action == "token_disable_extraordinary" && evidence == "" {
		return "", fmt.Errorf("extraordinary revocation requires signed evidence")
	}
	var managed int
	if err := tx.QueryRowContext(ctx, "SELECT CASE WHEN "+lifecycleManagedSQL6572("?")+" THEN 1 ELSE 0 END", id, id).Scan(&managed); err != nil {
		return "", err
	}
	if managed == 1 {
		if action != "token_disable_extraordinary" {
			return "", errLifecycleRequired6572
		}
		if err := startLifecyclePermit6572(ctx, tx, id, id, "extraordinary_revocation", ""); err != nil {
			return "", err
		}
	}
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
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, action, actor, id, fmt.Sprintf("dependent_campaigns_disabled=%d%s", disabled, evidence), at)
	if err != nil {
		return "", fmt.Errorf("token disable audit: %w", err)
	}
	if managed == 1 {
		if _, err = tx.ExecContext(ctx, `UPDATE owner_lifecycle_campaigns_6572 SET generation=generation+1,token_authorization_generation=0,state='blocked',held=0,updated_at=? WHERE token_id=?`, at, id); err != nil {
			return "", err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE owner_lifecycle_tokens_6572 SET generation=generation+1,state='blocked',held=0,updated_at=? WHERE token_id=?`, at, id); err != nil {
			return "", err
		}
		if err = endLifecyclePermit6572(ctx, tx); err != nil {
			return "", err
		}
	}
	return at, nil
}
