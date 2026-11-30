package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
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
			return ErrAdminTokenReplayStateConflict
		}
		// Iter5030: the durable receipt timestamp is a shared CAS version
		// for token, dependent campaigns and audit. Validate it before
		// consulting dependent records, and reject non-canonical encodings
		// that could otherwise compare equal as timestamps but differ as
		// SQLite TEXT values. Corrupt receipts must fail closed.
		receiptVersion, parseErr := parseTime(receiptAt)
		if parseErr != nil || formatTime(receiptVersion) != receiptAt {
			return ErrAdminTokenReplayStateConflict
		}
		var exists int
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM faucet_tokens WHERE id=? AND enabled=0 AND updated_at=?`, id, receiptAt).Scan(&exists); err != nil {
			return err
		}
		if exists != 1 {
			return ErrAdminTokenReplayStateConflict
		}
		// Iter5041: the token itself must predate the durable disable receipt.
		// A restored/replaced token row with the same ID and copied version
		// must not inherit an older administrative revocation proof.
		var tokenCreatedText string
		if err = tx.QueryRowContext(ctx, `SELECT created_at FROM faucet_tokens WHERE id=?`, id).Scan(&tokenCreatedText); err != nil {
			return err
		}
		tokenCreatedAt, parseErr := parseTime(tokenCreatedText)
		if parseErr != nil || formatTime(tokenCreatedAt) != tokenCreatedText || tokenCreatedAt.After(receiptVersion) {
			return ErrAdminTokenReplayStateConflict
		}
		// Iter5019: a durable receipt cannot certify a revocation if its
		// corresponding audit record was removed or altered. Verify the
		// original actor and exact cascade version before accepting replay.
		// A matching audit identity alone is insufficient if its cascade
		// evidence has been corrupted. Validate the original detail format
		// rather than accepting an arbitrary audit row as proof of disable.
		var auditDetail string
		if err = tx.QueryRowContext(ctx, `SELECT detail FROM admin_audit_logs WHERE action='token_disable' AND actor=? AND target=? AND created_at=?`, actor, id, receiptAt).Scan(&auditDetail); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrAdminTokenReplayStateConflict
			}
			return err
		}
		// Reject ambiguous duplicate audit evidence rather than relying on
		// whichever row QueryRow happens to return first.
		var matchingAudits int
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_disable' AND actor=? AND target=? AND created_at=?`, actor, id, receiptAt).Scan(&matchingAudits); err != nil {
			return err
		}
		if matchingAudits != 1 {
			return ErrAdminTokenReplayStateConflict
		}
		const prefix = "dependent_campaigns_disabled="
		if !strings.HasPrefix(auditDetail, prefix) {
			return ErrAdminTokenReplayStateConflict
		}
		cascadeCount, countErr := strconv.ParseUint(strings.TrimPrefix(auditDetail, prefix), 10, 64)
		if countErr != nil || fmt.Sprintf("%s%d", prefix, cascadeCount) != auditDetail {
			return ErrAdminTokenReplayStateConflict
		}
		// Iter5026: the audit count must be backed by exactly that many
		// dependent campaigns still carrying the original cascade version.
		// A syntactically valid but inflated count must not certify replay.
		// Later edits intentionally invalidate the old proof (fail closed).
		var originalCascadeVersions int64
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns WHERE token_id=? AND enabled=0 AND updated_at=?`, id, receiptAt).Scan(&originalCascadeVersions); err != nil {
			return err
		}
		if cascadeCount != uint64(originalCascadeVersions) {
			return ErrAdminTokenReplayStateConflict
		}
		// Iter5038: a campaign inserted after the original disable must not
		// masquerade as an original cascade participant by copying its version.
		// Validate creation chronology for every campaign counted as evidence.
		var cascadeRows *sql.Rows
		cascadeRows, err = tx.QueryContext(ctx, `SELECT created_at FROM campaigns WHERE token_id=? AND enabled=0 AND updated_at=?`, id, receiptAt)
		if err != nil {
			return err
		}
		invalidCreation := false
		for cascadeRows.Next() {
			var createdText string
			if err = cascadeRows.Scan(&createdText); err != nil {
				break
			}
			createdAt, parseErr := parseTime(createdText)
			if parseErr != nil || formatTime(createdAt) != createdText || createdAt.After(receiptVersion) {
				invalidCreation = true
				break
			}
		}
		if err == nil {
			err = cascadeRows.Err()
		}
		if closeErr := cascadeRows.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return err
		}
		if invalidCreation {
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
		cascadeAt := receiptVersion
		rows, queryErr := tx.QueryContext(ctx, `SELECT created_at,updated_at FROM campaigns WHERE token_id=? AND enabled=0`, id)
		if queryErr != nil {
			return queryErr
		}
		stale := false
		for rows.Next() {
			var createdText, versionText string
			if queryErr = rows.Scan(&createdText, &versionText); queryErr != nil {
				break
			}
			version, versionErr := parseTime(versionText)
			created, createdErr := parseTime(createdText)
			// Iter5046: all dependent campaigns, including those disabled
			// before the cascade, must have a valid chronological history.
			// A corrupted older campaign must not certify a clean replay.
			if versionErr != nil || createdErr != nil || formatTime(version) != versionText || formatTime(created) != createdText || created.After(version) {
				queryErr = ErrAdminTokenReplayStateConflict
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
		// Iter5045: a failed cursor close is a failed proof inspection.
		// Do not certify a durable replay after an incomplete SQLite read.
		if closeErr := rows.Close(); queryErr == nil {
			queryErr = closeErr
		}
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
	// Iter5034: keyed and unkeyed revocations must use the same monotonic
	// cascade version calculation. In particular, both paths now propagate
	// cursor-close failures and reject a missing enabled token before writes.
	now, err := s.monotonicTokenCascadeDisable4506(ctx, tx, id)
	if err != nil {
		return err
	}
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
