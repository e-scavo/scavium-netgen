package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

var ErrAdminInvitationRequestKeyConflict = errors.New("admin invitation request key conflict")
var ErrAdminInvitationReplayStateConflict = errors.New("admin invitation replay state conflict")

// CreateInvitationCodeWithAuditKey commits the invitation, audit and replay
// record atomically. Replays compare the current invitation with its saved
// response, rejecting intervening changes instead of returning stale state.
func (s *Store) CreateInvitationCodeWithAuditKey(ctx context.Context, code domain.InvitationCode, actor, key string) (domain.InvitationCode, error) {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return domain.InvitationCode{}, err
	}
	actor = strings.TrimSpace(actor)
	code.Code, code.CampaignID = strings.TrimSpace(code.Code), strings.TrimSpace(code.CampaignID)
	if actor == "" || !validAdminTokenKey4463(key) || code.Code == "" || code.CampaignID == "" || code.MaxUses < 0 || code.Uses < 0 || (code.MaxUses > 0 && code.Uses > code.MaxUses) {
		return domain.InvitationCode{}, errors.New("invalid invitation creation request")
	}
	hash := invitationCreationFingerprint5990(code, actor)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.InvitationCode{}, err
	}
	defer tx.Rollback()
	var oldHash, result, receiptAt string
	err = tx.QueryRowContext(ctx, `SELECT request_hash,result_json,created_at FROM admin_invitation_request_results WHERE actor=? AND request_key=?`, actor, key).Scan(&oldHash, &result, &receiptAt)
	if err == nil {
		if oldHash != hash {
			return domain.InvitationCode{}, ErrAdminInvitationRequestKeyConflict
		}
		var saved domain.InvitationCode
		if json.Unmarshal([]byte(result), &saved) != nil || saved.Code != code.Code || saved.CampaignID != code.CampaignID {
			return domain.InvitationCode{}, errors.New("invalid persisted invitation result")
		}
		// For a create receipt, creation, initial update and receipt times
		// must identify the same original audited transaction. Comparing the
		// row with JSON alone does not detect coordinated out-of-band edits.
		if saved.CreatedAt.IsZero() || formatTime(saved.CreatedAt) != receiptAt || !saved.UpdatedAt.Equal(saved.CreatedAt) {
			return domain.InvitationCode{}, ErrAdminInvitationReplayStateConflict
		}
		// Match the original immutable request policy, not only a cached JSON
		// that can be forged alongside the invitation row.
		if invitationCreationFingerprint5990(saved, actor) != oldHash {
			return domain.InvitationCode{}, ErrAdminInvitationReplayStateConflict
		}
		current, readErr := scanInvitationCode(tx.QueryRowContext(ctx, `SELECT code,campaign_id,max_uses,uses,enabled,created_at,updated_at FROM invitation_codes WHERE code=?`, code.Code))
		if readErr != nil || current.Code != saved.Code || current.CampaignID != saved.CampaignID || current.MaxUses != saved.MaxUses || current.Uses != saved.Uses || current.Enabled != saved.Enabled || !current.CreatedAt.Equal(saved.CreatedAt) || !current.UpdatedAt.Equal(saved.UpdatedAt) {
			return domain.InvitationCode{}, ErrAdminInvitationReplayStateConflict
		}
		auditOK, auditErr := adminReceiptAuditAt5922(ctx, tx, "invitation_create", actor, code.Code, code.CampaignID, receiptAt)
		if auditErr != nil {
			return domain.InvitationCode{}, auditErr
		}
		if !auditOK {
			return domain.InvitationCode{}, ErrAdminInvitationReplayStateConflict
		}
		if err = ctx.Err(); err != nil {
			return domain.InvitationCode{}, err
		}
		if err = tx.Commit(); err != nil {
			return domain.InvitationCode{}, err
		}
		return saved, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return domain.InvitationCode{}, err
	}
	now := time.Now().UTC()
	code.CreatedAt = now
	code.UpdatedAt = now
	res, err := tx.ExecContext(ctx, `INSERT INTO invitation_codes(code,campaign_id,max_uses,uses,enabled,created_at,updated_at) SELECT ?,?,?,?,?,?,? WHERE EXISTS(SELECT 1 FROM campaigns WHERE id=?)`, code.Code, code.CampaignID, code.MaxUses, code.Uses, boolInt(code.Enabled), formatTime(now), formatTime(now), code.CampaignID)
	if err != nil {
		return domain.InvitationCode{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return domain.InvitationCode{}, err
	}
	if n != 1 {
		return domain.InvitationCode{}, ErrNotFound
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES(?,?,?,?,?)`, "invitation_create", actor, code.Code, code.CampaignID, formatTime(now)); err != nil {
		return domain.InvitationCode{}, err
	}
	saved, err := scanInvitationCode(tx.QueryRowContext(ctx, `SELECT code,campaign_id,max_uses,uses,enabled,created_at,updated_at FROM invitation_codes WHERE code=?`, code.Code))
	if err != nil {
		return domain.InvitationCode{}, err
	}
	encoded, err := json.Marshal(saved)
	if err != nil {
		return domain.InvitationCode{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_invitation_request_results(actor,request_key,request_hash,result_json,created_at) VALUES(?,?,?,?,?)`, actor, key, hash, string(encoded), formatTime(now)); err != nil {
		return domain.InvitationCode{}, err
	}
	if err = ctx.Err(); err != nil {
		return domain.InvitationCode{}, err
	}
	if err = tx.Commit(); err != nil {
		return domain.InvitationCode{}, err
	}
	return saved, nil
}

// invitationCreationFingerprint5990 binds the saved result to the original
// invitation creation request. Use the same input fields on write and replay.
func invitationCreationFingerprint5990(code domain.InvitationCode, actor string) string {
	raw, _ := json.Marshal([]any{"invitation_create", actor, code.Code, code.CampaignID, code.MaxUses, code.Uses, code.Enabled})
	digest := sha256.Sum256(raw)
	return hex.EncodeToString(digest[:])
}
