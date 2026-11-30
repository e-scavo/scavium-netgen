package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRollback4620TokenAnyAuditPreserved(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	for _, action := range []string{"token_update", "token_disable", "token_authority_review"} {
		id := "token4620_" + action
		if _, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES (?,'T','Token','native','',18,'1','1',0,'','','',?,?)`, id, now, now); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES (?,'admin',?,'',?)`, action, id, now); err != nil {
			t.Fatal(err)
		}
		if err := s.DeleteFaucetToken(ctx, id); !errors.Is(err, ErrNotFound) {
			t.Fatalf("%s: %v", action, err)
		}
		var n int
		if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM faucet_tokens WHERE id=?`, id).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s retained=%d err=%v", action, n, err)
		}
	}
}

func TestRollback4621PendingRegistrationWithAuditPreserved(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	for _, id := range []string{"reg4621_audit", "reg4621_receipt", "reg4621_clean"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO token_registrations (id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) VALUES (?,'token4621','TOK','Token','erc20','',18,'1','','','pending','','','','',?,?)`, id, now, now); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES ('token_registration_review','admin','reg4621_audit','',?)`, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_registration_review_results(actor,request_key,registration_id,status,reason,created_at) VALUES ('admin','key4621','reg4621_receipt','rejected','',?)`, now); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"reg4621_audit", "reg4621_receipt"} {
		if err := s.DeleteTokenRegistration(ctx, id); !errors.Is(err, ErrNotFound) {
			t.Fatalf("%s: %v", id, err)
		}
		var n int
		if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM token_registrations WHERE id=?`, id).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s retained=%d err=%v", id, n, err)
		}
	}
	if err := s.DeleteTokenRegistration(ctx, "reg4621_clean"); err != nil {
		t.Fatalf("clean rollback: %v", err)
	}
}
