package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

func TestOwnerCampaign989UpdateNormalizesIdentityLikeCreate(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000001234")
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, enabled, owner_address, source, metadata, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?, ?, ?)`, "t989", "T989", "Test", "erc20", "0x0000000000000000000000000000000000000001", 18, "1", "0", owner.Hex(), "wallet_registration", "", formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "c989", Name: "before", TokenID: "t989", Scope: domain.CampaignScopePublic, Enabled: false}
	if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "admin"); err != nil {
		t.Fatal(err)
	}
	c.ID = " c989 "
	c.TokenID = " t989 "
	c.Name = " after "
	if _, err := s.UpdateOwnerCampaignWithAudit(ctx, owner, c, " admin "); err == nil {
		t.Fatal("noncanonical owner identifiers accepted")
	}
	c.ID = "c989"
	c.TokenID = "t989"
	updated, err := s.UpdateOwnerCampaignWithAudit(ctx, owner, c, " admin ")
	if err != nil {
		t.Fatalf("update should preserve canonical identifiers and normalize display fields: %v", err)
	}
	if updated.ID != "c989" || updated.TokenID != "t989" || updated.Name != "after" {
		t.Fatalf("unexpected updated identity: %+v", updated)
	}
}
