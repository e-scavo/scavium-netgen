package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

var ErrClaimControlRequestKeyConflict = errors.New("claim control request key conflict")
var ErrClaimControlReplayStateConflict = errors.New("claim control replay state conflict")
var ErrClaimControlNotEligible = errors.New("claim control transition not eligible")

// AdminClaimControlWithAuditKey commits the transition, audit and immutable
// result receipt in a single SQLite transaction. A replay never mutates state.
func (s *Store) AdminClaimControlWithAuditKey(ctx context.Context, retry bool, id, actor, key string) error {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return err
	}
	id, actor, key = strings.TrimSpace(id), strings.TrimSpace(actor), strings.TrimSpace(key)
	if id == "" || actor == "" || key == "" || len(key) > 128 {
		return errors.New("invalid claim control idempotency inputs")
	}
	operation, status, reason, action := "cancel", string(domain.ClaimStatusRejected), "cancelled by admin", "cancel_claim"
	if retry {
		operation, status, reason, action = "retry", string(domain.ClaimStatusQueued), "", "retry_claim"
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var oldOperation, oldID, oldStatus, oldUpdated string
	err = tx.QueryRowContext(ctx, `SELECT operation,claim_id,result_status,result_updated_at FROM admin_claim_control_results WHERE actor=? AND request_key=?`, actor, key).Scan(&oldOperation, &oldID, &oldStatus, &oldUpdated)
	if err == nil {
		if oldOperation != operation || oldID != id {
			return ErrClaimControlRequestKeyConflict
		}
		var currentStatus, currentUpdated string
		err = tx.QueryRowContext(ctx, `SELECT status,updated_at FROM requests WHERE id=?`, id).Scan(&currentStatus, &currentUpdated)
		if err == sql.ErrNoRows {
			return ErrClaimControlReplayStateConflict
		}
		if err != nil {
			return err
		}
		if currentStatus != oldStatus || currentUpdated != oldUpdated || oldUpdated == "" {
			return ErrClaimControlReplayStateConflict
		}
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err = rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return fmt.Errorf("audited administrative claim transition blocked: %w", err)
	}
	now := formatTime(time.Now().UTC())
	var result sql.Result
	if retry {
		result, err = tx.ExecContext(ctx, `UPDATE requests SET status=?,reason='',next_attempt_at=NULL,updated_at=? WHERE id=? AND (status=? OR (status=? AND COALESCE(TRIM(reason),'') != ?)) AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts WHERE claim_id=requests.id) AND NOT EXISTS (SELECT 1 FROM transactions WHERE request_id=requests.id)`, status, now, id, string(domain.ClaimStatusFailed), string(domain.ClaimStatusRejected), "cancelled by admin")
	} else {
		result, err = tx.ExecContext(ctx, `UPDATE requests SET status=?,reason=?,next_attempt_at=NULL,updated_at=? WHERE id=? AND status IN (?,?,?,?,?) AND NOT EXISTS (SELECT 1 FROM signed_transaction_attempts WHERE claim_id=requests.id) AND NOT EXISTS (SELECT 1 FROM transactions WHERE request_id=requests.id)`, status, reason, now, id, string(domain.ClaimStatusReceived), string(domain.ClaimStatusValidated), string(domain.ClaimStatusQueued), string(domain.ClaimStatusFailed), string(domain.ClaimStatusPaused))
	}
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrClaimControlNotEligible
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES(?,?,?,?,?)`, action, actor, id, "", now); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_claim_control_results(actor,request_key,operation,claim_id,result_status,result_updated_at,created_at) VALUES(?,?,?,?,?,?,?)`, actor, key, operation, id, status, now, now); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}
