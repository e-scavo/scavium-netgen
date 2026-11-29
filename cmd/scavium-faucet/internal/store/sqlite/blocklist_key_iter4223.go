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
	actor, requestKey, reason = strings.TrimSpace(actor), strings.TrimSpace(requestKey), strings.TrimSpace(reason)
	if actor == "" || requestKey == "" || len(requestKey) > 128 {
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
	var oldHash, oldOperation, oldType, oldValue, oldReason, oldGeneration string
	err = tx.QueryRowContext(ctx, `SELECT request_hash,operation,key_type,key_value,result_reason,state_generation FROM admin_blocklist_request_results WHERE actor=? AND request_key=?`, actor, requestKey).Scan(&oldHash, &oldOperation, &oldType, &oldValue, &oldReason, &oldGeneration)
	if err == nil {
		if oldHash != hash || oldOperation != operation || oldType != string(kt) || oldValue != canonical {
			return ErrBlocklistRequestKeyConflict
		}
		var currentReason, currentGeneration string
		stateErr := tx.QueryRowContext(ctx, `SELECT reason,blocked_at FROM admin_blocklist WHERE key_type=? AND key_value=?`, string(kt), canonical).Scan(&currentReason, &currentGeneration)
		if add {
			if stateErr != nil || currentReason != oldReason || oldGeneration == "" || currentGeneration != oldGeneration {
				return ErrBlocklistReplayStateConflict
			}
		} else if stateErr != sql.ErrNoRows {
			if stateErr != nil {
				return stateErr
			}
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
