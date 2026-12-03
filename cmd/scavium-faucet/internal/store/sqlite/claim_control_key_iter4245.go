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
	actor = strings.TrimSpace(actor)
	if id == "" || id != strings.TrimSpace(id) || actor == "" || !validAdminTokenKey4463(key) {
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
	var oldOperation, oldID, oldStatus, oldUpdated, oldSnapshot, receiptAt string
	err = tx.QueryRowContext(ctx, `SELECT operation,claim_id,result_status,result_updated_at,claim_snapshot_sha256,created_at
        FROM admin_claim_control_results WHERE actor=? AND request_key=?`, actor, key).
		Scan(&oldOperation, &oldID, &oldStatus, &oldUpdated, &oldSnapshot, &receiptAt)
	if err == nil {
		if oldOperation != operation || oldID != id {
			return ErrClaimControlRequestKeyConflict
		}
		var currentStatus, currentUpdated, currentReason, claimCreated string
		var nextAttempt sql.NullString
		err = tx.QueryRowContext(ctx, `SELECT status,updated_at,reason,next_attempt_at,created_at FROM requests WHERE id=?`, id).
			Scan(&currentStatus, &currentUpdated, &currentReason, &nextAttempt, &claimCreated)
		if err == sql.ErrNoRows {
			return ErrClaimControlReplayStateConflict
		}
		if err != nil {
			return err
		}
		// Iter5997: the receipt certifies one precise transition. It must not
		// accept a rewritten result status on older receipts without snapshots,
		// nor a moved receipt/audit time which no longer matches the row version.
		if oldStatus != status || currentStatus != status || currentUpdated != oldUpdated ||
			oldUpdated == "" || receiptAt != oldUpdated || currentReason != reason || nextAttempt.Valid {
			return ErrClaimControlReplayStateConflict
		}
		// Iter5998: legacy receipts have no snapshot, but their claim creation
		// still must be a canonical timestamp not later than the transition.
		created, createdErr := parseTime(claimCreated)
		updated, updatedErr := parseTime(oldUpdated)
		if createdErr != nil || updatedErr != nil || formatTime(created) != claimCreated ||
			formatTime(updated) != oldUpdated || created.After(updated) {
			return ErrClaimControlReplayStateConflict
		}
		// A receipt is not independent proof of a safe transition: the original
		// audit must still exist uniquely, and no payout may have appeared since.
		validAudit, err := adminReceiptAuditAt5922(ctx, tx, action, actor, id, "", receiptAt)
		if err != nil {
			return err
		}
		if !validAudit {
			return ErrClaimControlReplayStateConflict
		}
		var signed, broadcast int
		if err := tx.QueryRowContext(ctx, `SELECT
            (SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?),
            (SELECT COUNT(*) FROM transactions WHERE request_id=?)`, id, id).Scan(&signed, &broadcast); err != nil {
			return err
		}
		if signed != 0 || broadcast != 0 {
			return ErrClaimControlReplayStateConflict
		}
		if oldSnapshot != "" {
			currentSnapshot, err := claimControlSnapshot5947(ctx, tx, id)
			if err != nil {
				return err
			}
			if currentSnapshot != oldSnapshot {
				return ErrClaimControlReplayStateConflict
			}
		}
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err = rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return fmt.Errorf("audited administrative claim transition blocked: %w", err)
	}
	// Never move an administrative version backwards, including when a
	// historical or external writer persisted an updated_at in the future.
	nowTime := time.Now().UTC()
	var previousUpdated string
	if err := tx.QueryRowContext(ctx, `SELECT updated_at FROM requests WHERE id=?`, id).Scan(&previousUpdated); err != nil && err != sql.ErrNoRows {
		return err
	} else if err == nil && previousUpdated != "" {
		prior, parseErr := parseTime(previousUpdated)
		if parseErr != nil {
			return fmt.Errorf("invalid prior claim version: %w", parseErr)
		}
		if !nowTime.After(prior) {
			nowTime = prior.Add(time.Nanosecond)
		}
	}
	now := formatTime(nowTime)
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
	snapshot, err := claimControlSnapshot5947(ctx, tx, id)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_claim_control_results(
        actor,request_key,operation,claim_id,result_status,result_updated_at,created_at,claim_snapshot_sha256)
        VALUES(?,?,?,?,?,?,?,?)`, actor, key, operation, id, status, now, now, snapshot); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}
