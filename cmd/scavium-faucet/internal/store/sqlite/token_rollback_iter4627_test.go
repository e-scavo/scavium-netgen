package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRollback4627TokenReceiptWithoutAuditPreserved(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	for _, id := range []string{"token4627_receipt", "token4627_clean"} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES (?,'T','Token','native','',18,'1','1',0,'','','',?,?)`, id, now, now)
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO admin_token_request_results(actor,request_key,request_hash,result_json,created_at) VALUES ('admin','receipt4627','hash4627',?,?)`, `{"ID":"token4627_receipt"}`, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteFaucetToken(ctx, "token4627_receipt"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("receipt-backed token deleted: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM faucet_tokens WHERE id='token4627_receipt'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("retained count=%d err=%v", count, err)
	}
	if err := s.DeleteFaucetToken(ctx, "token4627_clean"); err != nil {
		t.Fatalf("clean rollback: %v", err)
	}
}
