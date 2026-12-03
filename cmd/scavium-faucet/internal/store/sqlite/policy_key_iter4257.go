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

var ErrAdminPolicyRequestKeyConflict = errors.New("admin policy request key conflict")
var ErrAdminPolicyReplayStateConflict = errors.New("admin policy replay state conflict")

// AdminRuntimePolicyWithAuditKey makes the mutation, audit and immutable
// receipt indivisible. A revision trigger also observes unkeyed policy writes.
func (s *Store) AdminRuntimePolicyWithAuditKey(ctx context.Context, clear bool, policy domain.RuntimePolicy, actor, key string, summarize func(domain.RuntimePolicy) string) error {
	if err := s.validateAuditWriteBoundary845(ctx); err != nil {
		return err
	}
	actor = strings.TrimSpace(actor)
	if actor == "" || !validAdminTokenKey4463(key) || summarize == nil {
		return errors.New("invalid keyed policy mutation")
	}
	if !clear {
		if err := validateRuntimePolicyForPersistence(policy); err != nil {
			return err
		}
	}
	operation := "set_runtime_policy"
	if clear {
		operation = "clear_runtime_policy"
	}
	payload, err := json.Marshal(policy)
	if err != nil {
		return err
	}
	if clear {
		payload = []byte("clear")
	}
	digestBytes := sha256.Sum256(append([]byte(operation+":"), payload...))
	digest := hex.EncodeToString(digestBytes[:])
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var oldOperation, oldDigest, receiptAt string
	var oldRevision int64
	err = tx.QueryRowContext(ctx, `SELECT operation,payload_digest,result_revision,created_at FROM admin_runtime_policy_request_results WHERE actor=? AND request_key=?`, actor, key).Scan(&oldOperation, &oldDigest, &oldRevision, &receiptAt)
	if err == nil {
		var boundFingerprint string
		if oldOperation != operation {
			return ErrAdminPolicyRequestKeyConflict
		}
		if oldDigest != digest {
			// V2 receipts bind the original audit, while pre-5934 receipts
			// retain the historical bare SHA256 payload digest.
			if !strings.HasPrefix(oldDigest, digest+".") {
				return ErrAdminPolicyRequestKeyConflict
			}
			boundFingerprint = strings.TrimPrefix(oldDigest, digest+".")
			if len(boundFingerprint) != 64 {
				return ErrAdminPolicyReplayStateConflict
			}
		}
		var currentRevision int64
		if err = tx.QueryRowContext(ctx, `SELECT revision FROM admin_runtime_policy_revision WHERE singleton=1`).Scan(&currentRevision); err != nil {
			return err
		}
		if currentRevision != oldRevision {
			return ErrAdminPolicyReplayStateConflict
		}
		stateOK, stateErr := policyReceiptStateCurrent5933(ctx, tx, clear, policy)
		if stateErr != nil {
			return stateErr
		}
		if !stateOK {
			return ErrAdminPolicyReplayStateConflict
		}
		auditOK, auditErr := policyReceiptAuditCurrent5933(ctx, tx, operation, actor, receiptAt, boundFingerprint)
		if auditErr != nil {
			return auditErr
		}
		if !auditOK {
			return ErrAdminPolicyReplayStateConflict
		}
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	before, err := readRuntimePolicy(ctx, tx)
	if err != nil {
		return err
	}
	if clear {
		_, err = tx.ExecContext(ctx, `DELETE FROM runtime_policy`)
	} else {
		err = replaceRuntimePolicyTx(ctx, tx, policy)
	}
	if err != nil {
		return err
	}
	// Keep one timestamp for the audit and its immutable keyed result.
	now := formatTime(time.Now().UTC())
	detail := summarize(before)
	digestWithEvidence := digest + "." + policyAuditFingerprint5934(operation, actor, detail, now)
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES(?,?,?,?,?)`, operation, actor, "policy", detail, now); err != nil {
		return err
	}
	var revision int64
	if err = tx.QueryRowContext(ctx, `SELECT revision FROM admin_runtime_policy_revision WHERE singleton=1`).Scan(&revision); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_runtime_policy_request_results(actor,request_key,operation,payload_digest,result_revision,created_at) VALUES(?,?,?,?,?,?)`, actor, key, operation, digestWithEvidence, revision, now); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}
