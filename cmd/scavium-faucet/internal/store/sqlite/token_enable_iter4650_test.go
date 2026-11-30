package sqlite

import (
	"context"
	"testing"
	"time"
)

// Catalog reactivation must fail closed for an unknown persisted asset type.
func TestToken4650EnableRejectsUnknownType(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('token4650','T','Token','unknown','',18,'1','1',0,'','','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetFaucetTokenEnabled(ctx, "token4650", true); err == nil {
		t.Fatal("unknown catalog type enabled")
	}
	var enabled int
	if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id='token4650'`).Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if enabled != 0 {
		t.Fatal("invalid token changed state")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET token_type='native' WHERE id='token4650'`); err != nil {
		t.Fatal(err)
	}
	if err := s.SetFaucetTokenEnabled(ctx, "token4650", true); err != nil {
		t.Fatalf("valid native token rejected: %v", err)
	}
	if err := s.SetFaucetTokenEnabled(ctx, "token4650", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET token_type='erc20' WHERE id='token4650'`); err != nil {
		t.Fatal(err)
	}
	if err := s.SetFaucetTokenEnabled(ctx, "token4650", true); err != nil {
		t.Fatalf("valid erc20 token rejected: %v", err)
	}
}

// A damaged legacy catalog entry must remain revocable, even though it cannot
// be reactivated until its type has been repaired.
func TestToken4651UnknownTypeCanBeDisabled(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('token4651','T','Token','unknown','',18,'1','1',1,'','','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetFaucetTokenEnabled(ctx, "token4651", false); err != nil {
		t.Fatalf("revocation blocked: %v", err)
	}
	var enabled int
	if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id='token4651'`).Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if enabled != 0 {
		t.Fatal("revocation did not persist")
	}
	if err := s.SetFaucetTokenEnabled(ctx, "token4651", true); err == nil {
		t.Fatal("invalid type reactivated")
	}
}
