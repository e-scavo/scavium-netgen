package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// TestOwnerCampaign3924LifecycleAtomicAudit exercises the complete owner
// mutation path against real SQLite rather than an in-memory service stub.
func TestOwnerCampaign3924LifecycleAtomicAudit(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token3924", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign3924", Name: "Before", TokenID: "token3924", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(100), Enabled: true}
	created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, owner.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if created.BudgetWei == nil || created.BudgetWei.Cmp(big.NewInt(100)) != 0 {
		t.Fatalf("create: %+v", created)
	}
	c.Name = "After"
	c.BudgetWei = big.NewInt(200)
	updated, err := s.UpdateOwnerCampaignWithAudit(ctx, owner, c, owner.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "After" || updated.BudgetWei.Cmp(big.NewInt(200)) != 0 {
		t.Fatalf("update: %+v", updated)
	}
	if err := s.DisableOwnerCampaignWithAudit(ctx, owner, c.ID, owner.Hex()); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || got.Enabled {
		t.Fatalf("disable: %+v %v", got, err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action IN ('campaign_create','campaign_update','campaign_disable')`, c.ID).Scan(&n); err != nil || n != 3 {
		t.Fatalf("audit count=%d err=%v", n, err)
	}
	if err := s.DisableOwnerCampaignWithAudit(ctx, owner, c.ID, owner.Hex()); err == nil {
		t.Fatal("duplicate disable accepted")
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=?`, c.ID).Scan(&n); err != nil || n != 3 {
		t.Fatalf("duplicate audit count=%d err=%v", n, err)
	}
}
