package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestTokenUpdate4201KeyCannotBypassVerifiedActivation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES('key4201','TOK','Token','native','',18,'1','0',0,'','admin','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	// Use the existing schema's required columns for the registration decision.
	_, err = s.db.ExecContext(ctx, `INSERT INTO token_registrations(id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) VALUES('registration4201','key4201','TOK','Token','native','',18,'1','0','','approved','verified_owner_onchain','challenge','','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	token, err := s.GetFaucetToken(ctx, "key4201")
	if err != nil {
		t.Fatal(err)
	}
	token.Enabled = true
	_, err = s.UpdateFaucetTokenWithAuditKey(ctx, token, "admin", "activate4201")
	if !errors.Is(err, ErrAuthorityRevalidationRequired) {
		t.Fatalf("keyed activation bypass: %v", err)
	}
	current, err := s.GetFaucetToken(ctx, "key4201")
	if err != nil || current.Enabled {
		t.Fatalf("activation persisted: %v %v", current.Enabled, err)
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='activate4201'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("ledger=%d %v", n, err)
	}
}
