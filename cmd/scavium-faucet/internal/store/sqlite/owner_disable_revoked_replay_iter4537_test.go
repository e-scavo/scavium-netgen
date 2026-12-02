package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// 5509: a previously disabled campaign is not changed by deactivating its
// token. Its replay receipt stays valid for the same owner and exact version;
// a fresh disable must still fail because the campaign is already disabled.
func TestOwnerCampaign4537DisableReplayAfterTokenInactivation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	if _, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4537", "TOK", "Token", owner.Hex(), now, now); err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4537", Name: "original", TokenID: "token4537", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "key4537"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "key4537"); err != nil {
		t.Fatalf("valid replay: %v", err)
	}
	var version string
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id=?`, c.ID).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=0 WHERE id=?`, c.TokenID); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "key4537"); err != nil {
		t.Fatalf("inactive-token replay of completed disable: %v", err)
	}
	if err := s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "new4537"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("revoked new request: %v", err)
	}
	var current string
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id=?`, c.ID).Scan(&current); err != nil {
		t.Fatal(err)
	}
	if current != version {
		t.Fatalf("revocation changed disabled campaign version: %s vs %s", current, version)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_request_results WHERE owner_address=?`, owner.Hex()).Scan(&count); err != nil || count != 1 {
		t.Fatalf("receipts: %d %v", count, err)
	}
}
