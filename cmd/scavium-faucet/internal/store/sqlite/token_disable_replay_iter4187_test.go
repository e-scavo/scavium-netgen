package sqlite

import (
	"context"
	"testing"
	"time"
)

func TestTokenDisable4187ReplayRejectsReenabledState(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('token4187','TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,enabled,created_at,updated_at) VALUES ('campaign4187','Campaign','token4187','public',1,?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.DisableTokenWithAuditKey(ctx, "token4187", "admin", "key4187"); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableTokenWithAuditKey(ctx, "token4187", "admin", "key4187"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=1 WHERE id='token4187'`); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableTokenWithAuditKey(ctx, "token4187", "admin", "key4187"); err == nil {
		t.Fatal("stale replay returned success after token reenable")
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=0 WHERE id='token4187'`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=1 WHERE id='campaign4187'`); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableTokenWithAuditKey(ctx, "token4187", "admin", "key4187"); err == nil {
		t.Fatal("stale replay returned success after campaign reenable")
	}
}
