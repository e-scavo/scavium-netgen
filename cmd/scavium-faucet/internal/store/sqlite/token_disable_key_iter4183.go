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
	if id == "" || id != strings.TrimSpace(id) {
		return errors.New("invalid token identifier")
	}
	actor = strings.TrimSpace(actor)
	if id == "" || actor == "" || !validAdminTokenKey4463(requestKey) {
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
	var oldHash, result, receiptAt string
	err = tx.QueryRowContext(ctx, `SELECT request_hash,result_json,created_at FROM admin_token_request_results WHERE actor=? AND request_key=?`, actor, requestKey).Scan(&oldHash, &result, &receiptAt)
	if err == nil {
		if oldHash != hash {
			return ErrAdminTokenRequestKeyConflict
		}
		if result != `{"status":"disabled"}` {
			return errors.New("invalid persisted token disable result")
		}
		var exists int
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM faucet_tokens WHERE id=? AND enabled=0 AND updated_at=?`, id, receiptAt).Scan(&exists); err != nil {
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
		// A dependent campaign can be re-enabled and disabled again after the
		// original cascade. Counting active campaigns alone would accept that
		// superseded receipt. Reject any dependent version newer than the receipt.
		// This intentionally fails closed for externally imported future versions.
		cascadeAt, parseErr := parseTime(receiptAt)
		if parseErr != nil {
			return parseErr
		}
		rows, queryErr := tx.QueryContext(ctx, `SELECT updated_at FROM campaigns WHERE token_id=? AND enabled=0`, id)
		if queryErr != nil {
			return queryErr
		}
		stale := false
		for rows.Next() {
			var versionText string
			if queryErr = rows.Scan(&versionText); queryErr != nil {
				break
			}
			var version time.Time
			version, queryErr = parseTime(versionText)
			if queryErr != nil {
				break
			}
			if version.After(cascadeAt) {
				stale = true
				break
			}
		}
		if queryErr == nil {
			queryErr = rows.Err()
		}
		rows.Close()
		if queryErr != nil {
			return queryErr
		}
		if stale {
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
	// Preserve monotonic versions so a disable receipt never predates the
	// enabled token version that it actually superseded.
	var priorText string
	if err := tx.QueryRowContext(ctx, `SELECT updated_at FROM faucet_tokens WHERE id=? AND enabled=1`, id).Scan(&priorText); err == nil {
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
	// A token revocation also disables dependent campaigns. Advance the shared
	// version beyond every affected campaign, not only beyond the token, so
	// campaign CAS clients cannot observe a timestamp rollback after cascade.
	rows, err := tx.QueryContext(ctx, `SELECT updated_at FROM campaigns WHERE token_id=? AND enabled=1`, id)
	if err != nil {
		return err
	}
	maxVersion, err := parseTime(now)
	if err != nil {
		rows.Close()
		return err
	}
	for rows.Next() {
		var text string
		if err = rows.Scan(&text); err != nil {
			break
		}
		var version time.Time
		version, err = parseTime(text)
		if err != nil {
			break
		}
		if !maxVersion.After(version) {
			maxVersion = version.Add(time.Nanosecond)
		}
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		return err
	}
	now = formatTime(maxVersion)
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
