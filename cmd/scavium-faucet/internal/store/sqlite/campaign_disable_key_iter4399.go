package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"time"
)

// ErrCampaignMutationKeyConflict4399 means that the key belongs to a different
// campaign or actor. Never interpret it as a successful retry.
var ErrCampaignMutationKeyConflict4399 = errors.New("campaign mutation idempotency key conflict")

// ErrCampaignUpdateReplayStale4427 indicates a committed update receipt whose
// policy has since been superseded; retrying it must not change current state.
var ErrCampaignUpdateReplayStale4427 = errors.New("campaign update receipt superseded by a later mutation")

// ErrCampaignDisableReplayStale4431 means an earlier disable receipt cannot be replayed after a later activation.
var ErrCampaignDisableReplayStale4431 = errors.New("campaign disable receipt superseded by later activation")

// ErrCampaignAlreadyDisabled4424 distinguishes an existing disabled campaign from a missing one.
var ErrCampaignAlreadyDisabled4424 = errors.New("campaign already disabled without matching receipt")

// DisableCampaignKey4399 atomically records the state transition, audit and
// immutable receipt. Replays never write a second audit entry.
func (s *Store) DisableCampaignKey4399(ctx context.Context, id, actor, key string) error {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return err
	}
	id, actor = strings.TrimSpace(id), strings.TrimSpace(actor)
	if id == "" || actor == "" || !validAdminTokenKey4463(key) {
		return errors.New("invalid campaign disable inputs")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var oldID, oldActor, receiptAt, receiptSnapshot string
	err = tx.QueryRowContext(ctx, `SELECT campaign_id,actor,created_at,campaign_snapshot_sha256 FROM admin_campaign_mutation_results WHERE operation='disable' AND request_key=?`, key).Scan(&oldID, &oldActor, &receiptAt, &receiptSnapshot)
	if err == nil {
		if oldID != id || oldActor != actor {
			return ErrCampaignMutationKeyConflict4399
		}
		var enabled int
		var updatedAt string
		if err := tx.QueryRowContext(ctx, `SELECT enabled,updated_at FROM campaigns WHERE id=?`, id).Scan(&enabled, &updatedAt); err != nil {
			return err
		}
		// A later edit or disable after reactivation supersedes this receipt.
		if enabled != 0 || updatedAt != receiptAt {
			return ErrCampaignDisableReplayStale4431
		}
		// Pre-073 receipts do not contain a full snapshot: preserve their
		// historical guards rather than inventing evidence after the fact.
		if receiptSnapshot != "" {
			currentSnapshot, snapshotErr := campaignDisableSnapshot5970(ctx, tx, id)
			if snapshotErr != nil {
				return snapshotErr
			}
			if currentSnapshot != receiptSnapshot {
				return ErrCampaignDisableReplayStale4431
			}
		}
		auditOK, auditErr := adminReceiptAuditAt5922(ctx, tx, "campaign_disable", actor, id, "", receiptAt)
		if auditErr != nil {
			return auditErr
		}
		if !auditOK {
			return ErrCampaignDisableReplayStale4431
		}
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	now := formatTime(time.Now().UTC())
	// The receipt timestamp must advance beyond the prior campaign version,
	// including a future-dated version restored from another process.
	var priorText string
	if err := tx.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id=? AND enabled=1`, id).Scan(&priorText); err == nil {
		prior, parseErr := parseTime(priorText)
		if parseErr != nil {
			return parseErr
		}
		current, parseErr := parseTime(now)
		if parseErr != nil {
			return parseErr
		}
		if !current.After(prior) {
			now = formatTime(prior.Add(time.Nanosecond))
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE campaigns SET enabled=0,updated_at=? WHERE id=? AND enabled=1`, now, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		var enabled int
		checkErr := tx.QueryRowContext(ctx, `SELECT enabled FROM campaigns WHERE id=?`, id).Scan(&enabled)
		if errors.Is(checkErr, sql.ErrNoRows) {
			return ErrNotFound
		}
		if checkErr != nil {
			return checkErr
		}
		if enabled == 0 {
			return ErrCampaignAlreadyDisabled4424
		}
		return errors.New("campaign disable did not change active row")
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES(?,?,?,?,?)`, "campaign_disable", actor, id, "", now); err != nil {
		return fmt.Errorf("campaign disable audit: %w", err)
	}
	// Save the complete post-transition state before committing the receipt.
	snapshot, err := campaignDisableSnapshot5970(ctx, tx, id)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_campaign_mutation_results(operation,request_key,campaign_id,actor,created_at,campaign_snapshot_sha256) VALUES('disable',?,?,?,?,?)`, key, id, actor, now, snapshot); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

// campaignUpdateFingerprint4402 deliberately excludes server-owned timestamps.
func campaignUpdateFingerprint4402(c domain.Campaign) string {
	budget := ""
	if c.BudgetWei != nil {
		budget = c.BudgetWei.String()
	}
	stamp := func(t *time.Time) string {
		if t == nil {
			return ""
		}
		return t.UTC().Format(time.RFC3339Nano)
	}
	b, _ := json.Marshal([]any{strings.TrimSpace(c.ID), strings.TrimSpace(c.Name), strings.TrimSpace(c.TokenID), string(c.Scope), budget, c.Enabled, stamp(c.StartsAt), stamp(c.EndsAt), strings.ToLower(c.OwnerAddress.Hex())})
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
