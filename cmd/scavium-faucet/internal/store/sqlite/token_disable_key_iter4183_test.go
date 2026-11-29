package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestTokenDisable4183DurableReplayConflictAndRollback(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	for _, id := range []string{"token4183a", "token4183b"} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'native','',18,'1','0',1,'','admin','',?,?)`, id, "TOK", "Token", now, now)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"token4183a", "token4183b"} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,enabled,created_at,updated_at) VALUES (?,?,?,'public',1,?,?)`, "campaign_"+id, "Test campaign", id, now, now)
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token4183a", "admin", "key4183"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token4183a", "admin", "key4183"); err != nil {
		t.Fatalf("replay: %v", err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token4183b", "admin", "key4183"); !errors.Is(err, ErrAdminTokenRequestKeyConflict) {
		t.Fatalf("collision: %v", err)
	}
	var cascadeEnabled int
	if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM campaigns WHERE id='campaign_token4183a'`).Scan(&cascadeEnabled); err != nil || cascadeEnabled != 0 {
		t.Fatalf("dependent campaign was not disabled: %d %v", cascadeEnabled, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='token4183a' AND action='token_disable'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit=%d err=%v", count, err)
	}
	_, err := s.db.ExecContext(ctx, `CREATE TRIGGER fail_token_key_4183 BEFORE INSERT ON admin_token_request_results BEGIN SELECT RAISE(ABORT,'ledger unavailable'); END`)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token4183b", "admin", "other4183"); err == nil {
		t.Fatal("expected ledger failure")
	}
	var enabled int
	if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id='token4183b'`).Scan(&enabled); err != nil || enabled != 1 {
		t.Fatalf("rollback enabled=%d err=%v", enabled, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='token4183b' AND action='token_disable'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("audit escaped rollback %d %v", count, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM campaigns WHERE id='campaign_token4183b'`).Scan(&cascadeEnabled); err != nil || cascadeEnabled != 1 {
		t.Fatalf("dependent campaign escaped rollback: %d %v", cascadeEnabled, err)
	}
	_, err = s.db.ExecContext(ctx, `DROP TRIGGER fail_token_key_4183`)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token4183b", "admin", "other4183"); err != nil {
		t.Fatal(err)
	}
}
