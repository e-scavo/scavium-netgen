package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
)

var ErrBlocklistRequestKeyConflict = errors.New("blocklist request key conflict")
var ErrBlocklistReplayStateConflict = errors.New("blocklist replay state conflict")

// AdminBlocklistWithAuditKey commits the mutation, audit and durable replay marker
// atomically. Replays never write a second audit and reject externally changed state.
func (s *Store) AdminBlocklistWithAuditKey(ctx context.Context, add bool, kt abuse.KeyType, value, reason, actor, requestKey string) error {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return err
	}
	actor, reason = strings.TrimSpace(actor), strings.TrimSpace(reason)
	if actor == "" || !validAdminTokenKey4463(requestKey) {
		return errors.New("invalid blocklist idempotency inputs")
	}
	if !abuse.ValidKeyType(kt) {
		return errors.New("invalid blocklist key type")
	}
	canonical := abuse.CanonicalizeBlocklistValue(kt, value)
	if canonical == "" {
		return errors.New("empty blocklist value")
	}
	operation := "blocklist_remove"
	if add {
		operation = "blocklist_add"
	}
	fingerprint := sha256.Sum256([]byte(fmt.Sprintf("%d:%s|%d:%s|%d:%s|%d:%s", len(operation), operation, len(kt), kt, len(canonical), canonical, len(reason), reason)))
	hash := hex.EncodeToString(fingerprint[:])
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var oldHash, oldOperation, oldType, oldValue, oldReason, oldGeneration, oldCreatedAt string
	err = tx.QueryRowContext(ctx, `SELECT request_hash,operation,key_type,key_value,result_reason,state_generation,created_at FROM admin_blocklist_request_results WHERE actor=? AND request_key=?`, actor, requestKey).Scan(&oldHash, &oldOperation, &oldType, &oldValue, &oldReason, &oldGeneration, &oldCreatedAt)
	if err == nil {
		if oldOperation != operation || oldType != string(kt) {
			return ErrBlocklistRequestKeyConflict
		}
		replayValue := canonical
		legacy := false
		if oldHash != hash || oldValue != canonical {
			// Iter5902: pre-normalization durable receipts used the lowercased
			// *textual* IP value when computing their keyed fingerprint.
			// Accept only the same historical input and hash; never widen the
			// actor/key identity to a different requested operation.
			if kt != abuse.KeyTypeIP || oldValue == canonical || oldValue != strings.ToLower(strings.TrimSpace(value)) || abuse.CanonicalizeBlocklistValue(kt, oldValue) != canonical {
				return ErrBlocklistRequestKeyConflict
			}
			legacyPreimage := fmt.Sprintf("%d:%s|%d:%s|%d:%s|%d:%s", len(operation), operation, len(kt), kt, len(oldValue), oldValue, len(reason), reason)
			legacyHash := sha256.Sum256([]byte(legacyPreimage))
			if oldHash != hex.EncodeToString(legacyHash[:]) {
				return ErrBlocklistRequestKeyConflict
			}
			replayValue = oldValue
			legacy = true
		}
		// Iter6005: the durable request hash binds the original reason, while
		// the receipt records the resulting reason. A coordinated edit of the
		// live row and cached result must not silently change that original
		// request. Insertions also share the audit/receipt timestamp with the
		// blocked row; removals never carry an entry generation.
		if oldReason != reason {
			return ErrBlocklistReplayStateConflict
		}
		if add {
			version, parseErr := parseTime(oldCreatedAt)
			if oldGeneration != oldCreatedAt || parseErr != nil || formatTime(version) != oldCreatedAt {
				return ErrBlocklistReplayStateConflict
			}
		} else if oldGeneration != "" {
			return ErrBlocklistReplayStateConflict
		}
		var currentReason, currentGeneration string
		stateErr := tx.QueryRowContext(ctx, `SELECT reason,blocked_at FROM admin_blocklist WHERE key_type=? AND key_value=?`, string(kt), replayValue).Scan(&currentReason, &currentGeneration)
		if add {
			if stateErr != nil || currentReason != oldReason || oldGeneration == "" || currentGeneration != oldGeneration {
				return ErrBlocklistReplayStateConflict
			}
			// Iter5898: a second legacy textual row is a competing state
			// even if the canonical row and generation remain unchanged.
			if kt == abuse.KeyTypeIP {
				aliases, err := blocklistLegacyIPKeys5895(ctx, tx, canonical)
				if err != nil {
					return err
				}
				if legacy {
					if len(aliases) != 1 || aliases[0] != replayValue {
						return ErrBlocklistReplayStateConflict
					}
					var existing string
					err = tx.QueryRowContext(ctx, `SELECT key_value FROM admin_blocklist WHERE key_type='ip' AND key_value=?`, canonical).Scan(&existing)
					if err == nil {
						return ErrBlocklistReplayStateConflict
					}
					if !errors.Is(err, sql.ErrNoRows) {
						return err
					}
				} else if len(aliases) > 0 {
					return ErrBlocklistReplayStateConflict
				}
			}
		} else {
			if stateErr != sql.ErrNoRows {
				if stateErr != nil {
					return stateErr
				}
				return ErrBlocklistReplayStateConflict
			}
			// Iter5896: the canonical key can be absent while a legacy
			// textual spelling of the same IP has been re-blocked.
			if kt == abuse.KeyTypeIP {
				aliases, err := blocklistLegacyIPKeys5895(ctx, tx, canonical)
				if err != nil {
					return err
				}
				if len(aliases) > 0 {
					return ErrBlocklistReplayStateConflict
				}
			}
		}
		// Iter5907: the state check alone cannot prove that the original
		// keyed administrative action was audited. A missing, altered or
		// ambiguous audit must never be reported as a durable success.
		currentAudit, auditErr := blocklistReceiptAuditCurrent5907(ctx, tx, oldOperation, actor, oldType, oldCreatedAt)
		if auditErr != nil {
			return auditErr
		}
		if !currentAudit {
			return ErrBlocklistReplayStateConflict
		}
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	now := formatTime(time.Now().UTC())
	if add {
		_, err = tx.ExecContext(ctx, `INSERT INTO admin_blocklist(key_type,key_value,reason,blocked_at) VALUES(?,?,?,?) ON CONFLICT(key_type,key_value) DO UPDATE SET reason=excluded.reason,blocked_at=excluded.blocked_at`, string(kt), canonical, reason, now)
	} else {
		_, err = tx.ExecContext(ctx, `DELETE FROM admin_blocklist WHERE key_type=? AND key_value=?`, string(kt), canonical)
	}
	if err != nil {
		return err
	}
	if !add {
		if err := removeBlocklistLegacyIPAliases5895(ctx, tx, kt, canonical); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES(?,?,?,?,?)`, operation, actor, "blocklist", string(kt), now); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_blocklist_request_results(actor,request_key,request_hash,operation,key_type,key_value,result_reason,created_at,state_generation) VALUES(?,?,?,?,?,?,?,?,?)`, actor, requestKey, hash, operation, string(kt), canonical, reason, now, func() string {
		if add {
			return now
		}
		return ""
	}()); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}
