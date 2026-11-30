package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestToken4633RollbackPreservesRequests(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	tokenID := "token4633"
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES (?,'T','Token','native','',18,'1','1',0,'','','',?,?)`, tokenID, formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,token_id,token_symbol,token_type,token_address,token_decimals,amount_wei,status,reason,retry_count,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, "claim4633", "0x0000000000000000000000000000000000000001", tokenID, "T", "native", "", 18, "1", "pending", "", 0, formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteFaucetToken(ctx, tokenID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("request-linked token deleted: %v", err)
	}
	if _, err := s.GetFaucetToken(ctx, tokenID); err != nil {
		t.Fatal(err)
	}
	cleanID := "token4634_clean"
	_, err = s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES (?,'T','Token','native','',18,'1','1',0,'','','',?,?)`, cleanID, formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteFaucetToken(ctx, cleanID); err != nil {
		t.Fatalf("clean rollback: %v", err)
	}
}
