package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A historical immutable receipt has no snapshot column value. Migration 072
// must preserve it and the original status/audit/history checks on replay.
func TestClaimControl5952HistoricReceiptStillReplaysAfterMigration(t *testing.T) {
	for _, retry := range []bool{false, true} {
		t.Run(map[bool]string{true: "retry", false: "cancel"}[retry], func(t *testing.T) {
			s := openTempStore(t)
			ctx := context.Background()
			claim := testClaim("claim5952")
			claim.Status = domain.ClaimStatusQueued
			status, reason, operation, action := "rejected", "cancelled by admin", "cancel", "cancel_claim"
			if retry {
				status, reason, operation, action = "queued", "", "retry", "retry_claim"
			}
			if _, err := s.CreateClaim(ctx, claim); err != nil {
				t.Fatal(err)
			}
			at := "2026-07-07T18:00:00Z"
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status=?,reason=?,next_attempt_at=NULL,updated_at=? WHERE id=?`, status, reason, at, claim.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES(?,'operator',?,'',?)`, action, claim.ID, at); err != nil {
				t.Fatal(err)
			}
			// Emulate pre-072 SQL INSERT without the newly added column.
			if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_claim_control_results(actor,request_key,operation,claim_id,result_status,result_updated_at,created_at) VALUES('operator','key5952',?,?,?,?,?)`, operation, claim.ID, status, at, at); err != nil {
				t.Fatal(err)
			}
			if err := s.Migrate(ctx); err != nil {
				t.Fatalf("idempotent migration: %v", err)
			}
			var snapshot string
			if err := s.db.QueryRowContext(ctx, "SELECT claim_snapshot_sha256 FROM admin_claim_control_results WHERE request_key='key5952'").Scan(&snapshot); err != nil || snapshot != "" {
				t.Fatalf("legacy snapshot=%q err=%v", snapshot, err)
			}
			if err := s.AdminClaimControlWithAuditKey(ctx, retry, claim.ID, "operator", "key5952"); err != nil {
				t.Fatalf("legacy replay: %v", err)
			}
		})
	}
}

// Reproduce a file with all migrations through 071: the schema-tracking record
// and the absent column must be upgraded in place with existing data intact.
func TestClaimControl5953UpgradePre072DatabaseInPlace(t *testing.T) {
	s := openTempStore(t)
	ctx := context.Background()
	// Persist a receipt before downgrading the schema so the upgrade also
	// proves that existing rows survive without any receipt rewrite.
	legacy := testClaim("claim5953old")
	legacy.Status = domain.ClaimStatusFailed
	if _, err := s.CreateClaim(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	at := "2026-07-07T18:00:00Z"
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='queued',reason='',next_attempt_at=NULL,updated_at=? WHERE id=?`, at, legacy.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES('retry_claim','operator',?,'',?)`, legacy.ID, at); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_claim_control_results(actor,request_key,operation,claim_id,result_status,result_updated_at,created_at) VALUES('operator','key5953old','retry',?,'queued',?,?)`, legacy.ID, at, at); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `ALTER TABLE admin_claim_control_results DROP COLUMN claim_snapshot_sha256`); err != nil {
		t.Fatalf("simulate pre-072 schema: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM schema_migrations WHERE name='072_admin_claim_control_receipt_snapshot.sql'`); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("upgrade pre-072 database: %v", err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("repeat upgrade: %v", err)
	}
	if err := s.AdminClaimControlWithAuditKey(ctx, true, legacy.ID, "operator", "key5953old"); err != nil {
		t.Fatalf("historic receipt after upgrade: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info('admin_claim_control_results') WHERE name='claim_snapshot_sha256'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("column count=%d err=%v", count, err)
	}
	claim := testClaim("claim5953")
	claim.Status = domain.ClaimStatusFailed
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminClaimControlWithAuditKey(ctx, true, claim.ID, "operator", "key5953"); err != nil {
		t.Fatal(err)
	}
	var digest string
	if err := s.db.QueryRowContext(ctx, `SELECT claim_snapshot_sha256 FROM admin_claim_control_results WHERE request_key='key5953'`).Scan(&digest); err != nil || len(digest) != 64 {
		t.Fatalf("new snapshot len=%d err=%v", len(digest), err)
	}
}
