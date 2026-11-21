package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

func TestOwnerListingIter1289ZeroIdentityAndCaseInsensitiveOwner(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	if _, err := s.ListCampaignsByOwner(ctx, common.Address{}, 10, 0); err == nil {
		t.Fatal("zero owner accepted")
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token", "TKN", "Token", owner.Hex(), formatTime(time.Now().UTC()), formatTime(time.Now().UTC()))
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO campaigns (id, name, token_id, scope, budget_wei, enabled, owner_address, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, "case1289", "case", "token", "public", "", 0, owner.Hex(), formatTime(time.Now().UTC()), formatTime(time.Now().UTC()))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := s.ListCampaignsByOwner(ctx, owner, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].ID != "case1289" {
		t.Fatalf("unexpected owner rows: %+v", rows)
	}
}
