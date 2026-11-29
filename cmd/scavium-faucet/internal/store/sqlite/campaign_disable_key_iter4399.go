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

// DisableCampaignKey4399 atomically records the state transition, audit and
// immutable receipt. Replays never write a second audit entry.
func (s *Store) DisableCampaignKey4399(ctx context.Context, id, actor, key string) error {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return err
	}
	id, actor = strings.TrimSpace(id), strings.TrimSpace(actor)
	if id == "" || actor == "" || key == "" || len(key) > 200 || strings.TrimSpace(key) != key || strings.IndexFunc(key, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
		return errors.New("invalid campaign disable inputs")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var oldID, oldActor string
	err = tx.QueryRowContext(ctx, `SELECT campaign_id,actor FROM admin_campaign_mutation_results WHERE operation='disable' AND request_key=?`, key).Scan(&oldID, &oldActor)
	if err == nil {
		if oldID != id || oldActor != actor {
			return ErrCampaignMutationKeyConflict4399
		}
		var enabled int
		if err := tx.QueryRowContext(ctx, `SELECT enabled FROM campaigns WHERE id=?`, id).Scan(&enabled); err != nil {
			return err
		}
		if enabled != 0 {
			return errors.New("campaign changed after disable receipt")
		}
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	now := formatTime(time.Now().UTC())
	res, err := tx.ExecContext(ctx, `UPDATE campaigns SET enabled=0,updated_at=? WHERE id=? AND enabled=1`, now, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrNotFound
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES(?,?,?,?,?)`, "campaign_disable", actor, id, "", now); err != nil {
		return fmt.Errorf("campaign disable audit: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_campaign_mutation_results(operation,request_key,campaign_id,actor,created_at) VALUES('disable',?,?,?,?)`, key, id, actor, now); err != nil {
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
