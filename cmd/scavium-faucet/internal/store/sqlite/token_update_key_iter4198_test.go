package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestTokenUpdate4198DurableReplayConflictRollback(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES('update4198','TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	original, err := s.GetFaucetToken(ctx, "update4198")
	if err != nil {
		t.Fatal(err)
	}
	req := original
	req.Name = "New Token"
	req.AmountWei = big.NewInt(2)
	first, err := s.UpdateFaucetTokenWithAuditKey(ctx, req, "operator", "key4198")
	if err != nil {
		t.Fatal(err)
	}
	replay, err := s.UpdateFaucetTokenWithAuditKey(ctx, req, "operator", "key4198")
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if first.Name != replay.Name || !first.UpdatedAt.Equal(replay.UpdatedAt) {
		t.Fatalf("replay mismatch: %#v %#v", first, replay)
	}
	changed := req
	changed.Name = "Other"
	if _, err := s.UpdateFaucetTokenWithAuditKey(ctx, changed, "operator", "key4198"); !errors.Is(err, ErrAdminTokenRequestKeyConflict) {
		t.Fatalf("conflict: %v", err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "update4198", "operator", "key4198"); !errors.Is(err, ErrAdminTokenRequestKeyConflict) {
		t.Fatalf("cross operation: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='update4198' AND action='token_update'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit=%d %v", count, err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TRIGGER fail_update4198 BEFORE INSERT ON admin_token_request_results BEGIN SELECT RAISE(ABORT,'ledger failed'); END`)
	if err != nil {
		t.Fatal(err)
	}
	next := req
	next.Name = "Next"
	if _, err := s.UpdateFaucetTokenWithAuditKey(ctx, next, "operator", "key4198b"); err == nil {
		t.Fatal("expected ledger failure")
	}
	current, err := s.GetFaucetToken(ctx, "update4198")
	if err != nil || current.Name != "New Token" {
		t.Fatalf("rollback: %v %v", current.Name, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='update4198' AND action='token_update'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit rollback=%d %v", count, err)
	}
	_, err = s.db.ExecContext(ctx, `DROP TRIGGER fail_update4198`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateFaucetTokenWithAuditKey(ctx, next, "operator", "key4198b"); err != nil {
		t.Fatal(err)
	}
	_ = domain.TokenTypeNative
}
