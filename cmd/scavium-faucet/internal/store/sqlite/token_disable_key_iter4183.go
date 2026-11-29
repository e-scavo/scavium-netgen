package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrAdminTokenRequestKeyConflict = errors.New("admin token request key conflict")
var ErrAdminTokenReplayStateConflict = errors.New("admin token replay state conflict")

// DisableTokenWithAuditKey is the durable, atomic form of administrative token
// disable. The replay ledger, dependent campaign cascade and audit share one
// SQLite transaction. Existing non-keyed clients keep their original contract.
func (s *Store) DisableTokenWithAuditKey(ctx context.Context, id, actor, requestKey string) error {
	if err := s.requireAuditWriteContext844(ctx); err != nil {
		return err
	}
	id, actor, requestKey = strings.TrimSpace(id), strings.TrimSpace(actor), strings.TrimSpace(requestKey)
	if id == "" || actor == "" || requestKey == "" || len(requestKey) > 128 {
		return errors.New("invalid token disable request")
	}
	raw, _ := json.Marshal([]string{"token_disable", id, actor})
	digest := sha256.Sum256(raw)
	hash := hex.EncodeToString(digest[:])
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var oldHash, result string
	err = tx.QueryRowContext(ctx, `SELECT request_hash,result_json FROM admin_token_request_results WHERE actor=? AND request_key=?`, actor, requestKey).Scan(&oldHash, &result)
	if err == nil {
		if oldHash != hash {
			return ErrAdminTokenRequestKeyConflict
		}
		if result != `{"status":"disabled"}` {
			return errors.New("invalid persisted token disable result")
		}
		var exists int
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM faucet_tokens WHERE id=? AND enabled=0`, id).Scan(&exists); err != nil {
			return err
		}
		if exists != 1 {
			return ErrAdminTokenReplayStateConflict
		}
		var activeCampaigns int
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns WHERE token_id=? AND enabled=1`, id).Scan(&activeCampaigns); err != nil {
			return err
		}
		if activeCampaigns != 0 {
			return ErrAdminTokenReplayStateConflict
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		return tx.Commit()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	now := formatTime(time.Now().UTC())
	res, err := tx.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=0,updated_at=? WHERE id=? AND enabled=1`, now, id)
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
	cascaded, err := tx.ExecContext(ctx, `UPDATE campaigns SET enabled=0,updated_at=? WHERE token_id=? AND enabled=1`, now, id)
	if err != nil {
		return err
	}
	count, err := cascaded.RowsAffected()
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs (action,actor,target,detail,created_at) VALUES (?,?,?,?,?)`, "token_disable", actor, id, fmt.Sprintf("dependent_campaigns_disabled=%d", count), now); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_token_request_results (actor,request_key,request_hash,result_json,created_at) VALUES (?,?,?,?,?)`, actor, requestKey, hash, `{"status":"disabled"}`, now); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}
