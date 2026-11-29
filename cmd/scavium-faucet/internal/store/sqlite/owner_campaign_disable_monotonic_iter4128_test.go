package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwnerCampaign4128DisableVersionMonotonicWithClockRollback(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4128", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4128", Name: "original", TokenID: "token4128", Scope: domain.CampaignScopePublic, Enabled: true}
	_, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatal(err)
	}
	future := formatTime(time.Now().UTC().Add(2 * time.Hour))
	if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at = ? WHERE id = ?`, future, c.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableOwnerCampaignWithAudit(ctx, owner, c.ID, "owner"); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	previous, err := parseTime(future)
	if err != nil {
		t.Fatal(err)
	}
	if !got.UpdatedAt.After(previous) {
		t.Fatalf("disable version did not advance: %s <= %s", got.UpdatedAt, future)
	}
	if got.Enabled {
		t.Fatal("campaign still enabled")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_disable' AND created_at=?`, c.ID, formatTime(got.UpdatedAt)).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audits=%d err=%v", count, err)
	}
	if err = s.DisableOwnerCampaignWithAudit(ctx, owner, c.ID, "owner"); err == nil {
		t.Fatal("second disable unexpectedly succeeded")
	}
}
