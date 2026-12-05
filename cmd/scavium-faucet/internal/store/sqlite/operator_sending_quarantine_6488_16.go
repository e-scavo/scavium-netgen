package sqlite

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/migrations"
)

// OperatorSendingQuarantine6488_16 is a permanent CONTAINMENT decision: it
// does not assert that a payment did not leave the RPC, and authorizes no send.
// Evidence/backup SHA256s refer to external operator-controlled files.
type OperatorSendingQuarantine6488_16 struct {
	ClaimID, Recipient, SenderAddress, OperatorID   string
	OriginalUpdatedAt, EvidenceSHA256, BackupSHA256 string
	ChainID                                         int64
}

const operatorUnknownReason6488_16 = "operator quarantine: network outcome unknown (6488.16)"

var operatorSHA256Re6488_16 = regexp.MustCompile(`^[0-9a-f]{64}$`)

// QuarantineUnknownSending6488_16 atomically makes ONE unsigned ambiguous
// reservation non-queueable, records its authorization and prevents any future
// requests to the same recipient. It never labels a payout successful/failed,
// never creates a transaction, and never authorizes retransmission.
// The operator must independently preserve the backup and review evidence.
func (s *Store) QuarantineUnknownSending6488_16(ctx context.Context, req OperatorSendingQuarantine6488_16) error {
	if s == nil || s.db == nil || ctx == nil {
		return errors.New("quarantine requires store and context")
	}
	if req.ClaimID == "" || req.ClaimID != strings.TrimSpace(req.ClaimID) || len(req.ClaimID) > 200 ||
		req.OperatorID == "" || req.OperatorID != strings.TrimSpace(req.OperatorID) || len(req.OperatorID) > 120 ||
		req.ChainID <= 0 || !common.IsHexAddress(req.Recipient) || !common.IsHexAddress(req.SenderAddress) ||
		!operatorSHA256Re6488_16.MatchString(req.EvidenceSHA256) || !operatorSHA256Re6488_16.MatchString(req.BackupSHA256) {
		return errors.New("invalid explicit quarantine identity or evidence")
	}
	timestamp, err := time.Parse(time.RFC3339Nano, req.OriginalUpdatedAt)
	if err != nil || timestamp.UTC().Format(time.RFC3339Nano) != req.OriginalUpdatedAt {
		return errors.New("invalid canonical original claim timestamp")
	}
	// This complete read-only inventory guards historical malformed journal and
	// other stranded rows. The write transaction below rechecks all critical
	// predicates to avoid a time-of-check/time-of-use authorization gap.
	inventory, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil {
		return fmt.Errorf("quarantine inventory: %w", err)
	}
	if len(inventory) != 1 || inventory[0].ClaimID != req.ClaimID || inventory[0].Classification != SendingNoJournal ||
		inventory[0].SignedAttemptCount != 0 || inventory[0].UnresolvedSignedAttemptCount != 0 ||
		inventory[0].UpdatedAt.UTC().Format(time.RFC3339Nano) != req.OriginalUpdatedAt {
		return errors.New("quarantine requires one unchanged unknown-broadcast sending reservation without journal")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return fmt.Errorf("quarantine blocked by reconciliation fence: %w", err)
	}
	var status, recipient, updated, created string
	var malformed, activeSending, attempts, transactions, unresolved, barriers, existing, otherClaims int
	err = tx.QueryRowContext(ctx, `SELECT status,address,updated_at,created_at,
  CASE WHEN typeof(status)!='text' OR typeof(address)!='text' OR typeof(updated_at)!='text' OR typeof(id)!='text' THEN 1 ELSE 0 END
  FROM requests WHERE id=?`, req.ClaimID).Scan(&status, &recipient, &updated, &created, &malformed)
	if err != nil {
		return fmt.Errorf("quarantine claim snapshot: %w", err)
	}
	if status != "sending" || malformed != 0 || !strings.EqualFold(recipient, req.Recipient) || updated != req.OriginalUpdatedAt ||
		!common.IsHexAddress(recipient) {
		return errors.New("quarantine claim state or recipient changed")
	}
	createdTime, err := time.Parse(time.RFC3339Nano, created)
	if err != nil || createdTime.After(timestamp) {
		return errors.New("quarantine claim chronology invalid")
	}
	err = tx.QueryRowContext(ctx, `SELECT
  (SELECT COUNT(*) FROM requests WHERE status='sending'),
  (SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?),
  (SELECT COUNT(*) FROM transactions WHERE request_id=?),
  (SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL),
  (SELECT COUNT(*) FROM broadcast_inflight),
  (SELECT COUNT(*) FROM operator_sending_quarantine_6488_16 WHERE claim_id=?),
  (SELECT COUNT(*) FROM requests WHERE id<>? AND LOWER(address)=LOWER(?) AND status IN ('received','validated','queued','sending'))`,
		req.ClaimID, req.ClaimID, req.ClaimID, req.ClaimID, req.Recipient).Scan(&activeSending, &attempts, &transactions, &unresolved, &barriers, &existing, &otherClaims)
	if err != nil {
		return fmt.Errorf("quarantine durable payout guards: %w", err)
	}
	if activeSending != 1 || attempts != 0 || transactions != 0 || unresolved != 0 || barriers != 0 || existing != 0 || otherClaims != 0 {
		return errors.New("quarantine blocked by active or contradictory payout evidence")
	}
	now := time.Now().UTC()
	if !now.After(timestamp) {
		now = timestamp.Add(time.Nanosecond)
	}
	nowText := formatTime(now)
	result, err := tx.ExecContext(ctx, `UPDATE requests SET status='paused',reason=?,next_attempt_at=NULL,updated_at=?
  WHERE id=? AND status='sending' AND updated_at=? AND LOWER(address)=LOWER(?)
  AND NOT EXISTS(SELECT 1 FROM signed_transaction_attempts WHERE claim_id=requests.id)
  AND NOT EXISTS(SELECT 1 FROM transactions WHERE request_id=requests.id)`,
		operatorUnknownReason6488_16, nowText, req.ClaimID, req.OriginalUpdatedAt, req.Recipient)
	if err != nil {
		return fmt.Errorf("quarantine state transition: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil || affected != 1 {
		return errors.New("quarantine compare-and-swap did not change exactly one reservation")
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO operator_sending_quarantine_6488_16
  (claim_id,recipient,sender_address,chain_id,original_updated_at,operator_id,evidence_sha256,backup_sha256,decision,decided_at)
  VALUES(?,?,?,?,?,?,?,?,?,?)`, req.ClaimID, common.HexToAddress(req.Recipient).Hex(), common.HexToAddress(req.SenderAddress).Hex(),
		req.ChainID, req.OriginalUpdatedAt, req.OperatorID, req.EvidenceSHA256, req.BackupSHA256,
		"quarantine_unknown_broadcast_no_journal", nowText)
	if err != nil {
		return fmt.Errorf("persist immutable quarantine: %w", err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES(?,?,?,?,?)`,
		"operator_sending_quarantine_6488_16", req.OperatorID, req.ClaimID,
		"outcome=unknown;no_payout_authorized;evidence_sha256="+req.EvidenceSHA256+";backup_sha256="+req.BackupSHA256, nowText)
	if err != nil {
		return fmt.Errorf("persist quarantine audit: %w", err)
	}
	var savedStatus, savedReason, savedHash string
	err = tx.QueryRowContext(ctx, `SELECT r.status,r.reason,q.evidence_sha256 FROM requests r
  JOIN operator_sending_quarantine_6488_16 q ON q.claim_id=r.id WHERE r.id=?`, req.ClaimID).Scan(&savedStatus, &savedReason, &savedHash)
	if err != nil || savedStatus != "paused" || savedReason != operatorUnknownReason6488_16 || savedHash != req.EvidenceSHA256 {
		return errors.New("quarantine atomic postcondition failed")
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

// OperatorQuarantineCount6488_16 is read-only and does not authorize reopening
// the reservation. Older databases without migration 102 return 0.
func (s *Store) OperatorQuarantineCount6488_16(ctx context.Context) (int, error) {
	if s == nil || s.db == nil || ctx == nil {
		return 0, errors.New("quarantine inspection requires store and context")
	}
	var exists int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='operator_sending_quarantine_6488_16'`).Scan(&exists)
	if err != nil {
		return 0, err
	}
	if exists == 0 {
		// A pre-migration database may legitimately have no quarantine table;
		// a migrated one may not silently lose that immutable evidence.
		var applied int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name='102_operator_sending_quarantine_6488_16.sql'`).Scan(&applied); err != nil {
			return 0, fmt.Errorf("quarantine schema marker inspection: %w", err)
		}
		if applied != 0 {
			return 0, errors.New("quarantine table missing after recorded migration")
		}
		return 0, nil
	}
	if err := s.VerifyOperatorQuarantineGuards6488_16(ctx); err != nil {
		return 0, err
	}
	var count int
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM operator_sending_quarantine_6488_16`).Scan(&count)
	return count, err
}

// RecipientQuarantined6488_16 is a read-only eligibility veto. SQL triggers
// independently enforce the same containment at the durable claim boundary.
func (s *Store) RecipientQuarantined6488_16(ctx context.Context, address common.Address) (bool, error) {
	if s == nil || s.db == nil || ctx == nil {
		return false, errors.New("quarantine eligibility requires store and context")
	}
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM operator_sending_quarantine_6488_16 WHERE LOWER(recipient)=LOWER(?)`, address.Hex()).Scan(&count)
	return count != 0, err
}

// VerifyOperatorQuarantineGuards6488_16 detects missing or altered SQL guard
// definitions on startup; migration markers alone cannot attest their presence.
func (s *Store) VerifyOperatorQuarantineGuards6488_16(ctx context.Context) error {
	if s == nil || s.db == nil || ctx == nil {
		return errors.New("quarantine schema verification requires store and context")
	}
	guards := [...]struct{ filename, name string }{
		{"103_operator_quarantine_immutable_update_6488_16.sql", "trg_operator_quarantine_no_update_6488_16"},
		{"104_operator_quarantine_immutable_delete_6488_16.sql", "trg_operator_quarantine_no_delete_6488_16"},
		{"105_operator_quarantine_claim_freeze_6488_16.sql", "trg_operator_quarantine_claim_freeze_6488_16"},
		{"106_operator_quarantine_claim_delete_6488_16.sql", "trg_operator_quarantine_claim_no_delete_6488_16"},
		{"107_operator_quarantine_address_insert_6488_16.sql", "trg_operator_quarantine_address_insert_6488_16"},
		{"108_operator_quarantine_address_update_6488_16.sql", "trg_operator_quarantine_address_update_6488_16"},
		{"109_operator_quarantine_entry_guard_6488_16.sql", "trg_operator_quarantine_entry_guard_6488_16"},
		{"110_operator_quarantine_signed_insert_6488_16.sql", "trg_operator_quarantine_signed_insert_6488_16"},
		{"111_operator_quarantine_transaction_insert_6488_16.sql", "trg_operator_quarantine_transaction_insert_6488_16"},
	}
	for _, guard := range guards {
		var installed string
		if err := s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?`, guard.name).Scan(&installed); err != nil {
			return fmt.Errorf("quarantine guard %s missing: %w", guard.name, err)
		}
		expected, err := fs.ReadFile(migrations.FS, guard.filename)
		if err != nil {
			return fmt.Errorf("quarantine expected DDL %s: %w", guard.name, err)
		}
		want, err := migrationTriggerTokens6131(string(expected))
		if err != nil {
			return err
		}
		got, err := migrationTriggerTokens6131(installed)
		if err != nil {
			return err
		}
		if len(got) != len(want) {
			return fmt.Errorf("quarantine guard %s altered", guard.name)
		}
		for i := range want {
			if got[i] != want[i] {
				return fmt.Errorf("quarantine guard %s altered", guard.name)
			}
		}
	}
	var tableSQL string
	if err := s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='table' AND name='operator_sending_quarantine_6488_16'`).Scan(&tableSQL); err != nil {
		return fmt.Errorf("quarantine table missing: %w", err)
	}
	expectedTable, err := fs.ReadFile(migrations.FS, "102_operator_sending_quarantine_6488_16.sql")
	if err != nil {
		return err
	}
	want, err := migrationDDLTokens6132(string(expectedTable))
	if err != nil {
		return err
	}
	got, err := migrationDDLTokens6132(tableSQL)
	if err != nil {
		return err
	}
	// SQLite strips IF NOT EXISTS from persisted CREATE TABLE statements.
	if len(want) > 6 && want[0] == "CREATE" && want[1] == "TABLE" && want[2] == "IF" && want[3] == "NOT" && want[4] == "EXISTS" {
		want = append(want[:2], want[5:]...)
	}
	if len(want) != len(got) {
		return errors.New("operator quarantine table definition mismatch")
	}
	for i := range want {
		if got[i] != want[i] {
			return errors.New("operator quarantine table definition mismatch")
		}
	}
	return nil
}
