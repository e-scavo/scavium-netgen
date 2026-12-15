package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"

	"github.com/ethereum/go-ethereum/common"
)

// Admin identity must come from the authenticated administrative middleware.
// This private service never accepts a Wallet proof as an admin credential.
type lifecycleAdminState6572 struct {
	Kind                 string `json:"kind"`
	ID                   string `json:"id"`
	Held                 bool   `json:"held"`
	RequiresReactivation bool   `json:"requires_reactivation"`
	ResourceVersion      string `json:"resource_version"`
	generation           int64
	ownHeld              bool
	rawState             string
}
type lifecycleAdminRequest6572 struct {
	Action          string `json:"action"`
	Reason          string `json:"reason"`
	RequestKey      string `json:"request_key"`
	ExpectedVersion string `json:"expected_version"`
}

func (r lifecycleRuntime6572) adminState(ctx context.Context, tx *sql.Tx, kind, id string) (lifecycleAdminState6572, error) {
	out := lifecycleAdminState6572{Kind: kind, ID: id}
	if !r.valid() {
		return out, errIntentIntegrity6572
	}
	switch kind {
	case "token":
		l, e := r.token(ctx, tx, id, common.Address{})
		if e != nil {
			return out, e
		}
		if l.mode != "managed" {
			return out, errLifecycleRequired6572
		}
		out.Held = l.held
		out.RequiresReactivation = l.held || l.state == "resume_required"
		out.ResourceVersion = l.version
		out.generation = l.generation
		var h int
		if e = tx.QueryRowContext(ctx, `SELECT state,held FROM owner_lifecycle_tokens_6572 WHERE token_id=?`, id).Scan(&out.rawState, &h); e != nil {
			return out, e
		}
		out.ownHeld = h == 1
	case "campaign":
		c, e := r.campaign(ctx, tx, id, common.Address{})
		if e != nil {
			return out, e
		}
		if c.token.mode != "managed" {
			return out, errLifecycleRequired6572
		}
		out.Held = c.held
		out.RequiresReactivation = c.held || c.state == "resume_required"
		out.ResourceVersion = c.version
		out.generation = c.generation
		var h int
		if e = tx.QueryRowContext(ctx, `SELECT state,held FROM owner_lifecycle_campaigns_6572 WHERE campaign_id=?`, id).Scan(&out.rawState, &h); e != nil {
			return out, e
		}
		out.ownHeld = h == 1
	default:
		return out, ownerintent.ErrInvalidIntent
	}
	return out, nil
}
func (s *Store) readManagedAdminState6572(ctx context.Context, r lifecycleRuntime6572, kind, id string) (lifecycleAdminState6572, error) {
	tx, e := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return lifecycleAdminState6572{}, e
	}
	defer tx.Rollback()
	if e = verifyLifecycleGuards6572(ctx, tx); e != nil {
		return lifecycleAdminState6572{}, e
	}
	return r.adminState(ctx, tx, kind, id)
}
func validLifecycleAdminText6572(s string, n int) bool {
	if s == "" || len(s) > n || !utf8.ValidString(s) || strings.TrimSpace(s) != s {
		return false
	}
	for _, c := range s {
		if c < 32 || c >= 127 && c <= 159 {
			return false
		}
	}
	return true
}
func (s *Store) applyManagedAdminState6572(ctx context.Context, r lifecycleRuntime6572, actor, kind, id string, in lifecycleAdminRequest6572) (map[string]any, error) {
	if !validLifecycleAdminText6572(actor, 256) || !validLifecycleAdminText6572(id, 96) || !validLifecycleAdminText6572(in.Reason, 2000) || !ownerintent.ValidKey(in.RequestKey) || strings.HasPrefix(in.RequestKey, "deposit:") || !validIntentVersion6572(in.ExpectedVersion) || (in.Action != "hold" && in.Action != "release") || (kind != "token" && kind != "campaign") {
		return nil, ownerintent.ErrInvalidIntent
	}
	digest := lifecycleDigest6572("owner-admin-lifecycle/6572", actor, kind, id, in.Action, in.Reason, in.RequestKey, in.ExpectedVersion)
	tx, e := s.beginIntentWriter6572(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	if e = verifyLifecycleGuards6572(ctx, tx); e != nil {
		return nil, e
	}
	current, e := r.adminState(ctx, tx, kind, id)
	if e != nil {
		return nil, e
	}
	result := func(v lifecycleAdminState6572, audit int64, replayed bool) map[string]any {
		return map[string]any{"kind": v.Kind, "id": v.ID, "held": v.Held, "requires_reactivation": v.RequiresReactivation, "resource_version": v.ResourceVersion, "request_key": in.RequestKey, "audit_id": strconv.FormatInt(audit, 10), "replayed": replayed}
	}
	var oldDigest, oldVersion, oldKind, oldID, oldAt string
	var audit int64
	e = tx.QueryRowContext(ctx, `SELECT request_sha256,result_version,kind,resource_id,audit_id,created_at FROM owner_lifecycle_admin_receipts_6572 WHERE actor=? AND request_key=?`, actor, in.RequestKey).Scan(&oldDigest, &oldVersion, &oldKind, &oldID, &audit, &oldAt)
	if e == nil {
		if oldDigest != digest || oldKind != kind || oldID != id {
			return nil, errIntentKeyConflict6572
		}
		if oldVersion != current.ResourceVersion {
			return nil, errLifecycleVersion6572
		}
		var action, target, who, at, detail string
		if e = tx.QueryRowContext(ctx, `SELECT action,target,actor,created_at,detail FROM admin_audit_logs WHERE id=?`, audit).Scan(&action, &target, &who, &at, &detail); e != nil {
			return nil, e
		}
		if action != "admin_owner_lifecycle_"+in.Action+"_6572" || who != actor || target != id || at != oldAt || detail != fmt.Sprintf("kind=%s;request_key=%s;request_sha256=%s;reason=%q", kind, in.RequestKey, digest, in.Reason) {
			return nil, errIntentIntegrity6572
		}
		return result(current, audit, true), nil
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return nil, e
	}
	if current.ResourceVersion != in.ExpectedVersion {
		return nil, errLifecycleVersion6572
	}
	if current.rawState == "blocked" || current.ownHeld == (in.Action == "hold") {
		return nil, errLifecycleState6572
	}
	// Release clears only this explicit hold. An inherited hold remains in force;
	// no raw enabled flag, reserve, claim, registration or credit is changed.
	stamp := formatTime(time.Now().UTC())
	hold := 0
	if in.Action == "hold" {
		hold = 1
	}
	switch kind {
	case "token":
		if e = strictOne6572(tx.ExecContext(ctx, `UPDATE owner_lifecycle_tokens_6572 SET generation=generation+1,held=?,state='resume_required',updated_at=? WHERE token_id=? AND generation=?`, hold, stamp, id, current.generation)); e != nil {
			return nil, e
		}
		// Invalidate all dependent generations. Explicit campaign holds remain.
		if _, e = tx.ExecContext(ctx, `UPDATE owner_lifecycle_campaigns_6572 SET generation=generation+1,token_authorization_generation=0,state=CASE WHEN state='blocked' THEN 'blocked' ELSE 'resume_required' END,updated_at=? WHERE token_id=?`, stamp, id); e != nil {
			return nil, e
		}
	case "campaign":
		if e = strictOne6572(tx.ExecContext(ctx, `UPDATE owner_lifecycle_campaigns_6572 SET generation=generation+1,token_authorization_generation=0,held=?,state='resume_required',updated_at=? WHERE campaign_id=? AND generation=?`, hold, stamp, id, current.generation)); e != nil {
			return nil, e
		}
	}
	current, e = r.adminState(ctx, tx, kind, id)
	if e != nil {
		return nil, e
	}
	if !validIntentVersion6572(current.ResourceVersion) || !current.RequiresReactivation {
		return nil, errIntentIntegrity6572
	}
	res, e := tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES(?,?,?,?,?)`, "admin_owner_lifecycle_"+in.Action+"_6572", actor, id, fmt.Sprintf("kind=%s;request_key=%s;request_sha256=%s;reason=%q", kind, in.RequestKey, digest, in.Reason), stamp)
	if e != nil {
		return nil, e
	}
	audit, e = res.LastInsertId()
	if e != nil || audit <= 0 {
		return nil, errIntentIntegrity6572
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO owner_lifecycle_admin_receipts_6572(actor,request_key,kind,resource_id,request_sha256,result_version,audit_id,created_at) VALUES(?,?,?,?,?,?,?,?)`, actor, in.RequestKey, kind, id, digest, current.ResourceVersion, audit, stamp); e != nil {
		return nil, e
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return result(current, audit, false), nil
}
