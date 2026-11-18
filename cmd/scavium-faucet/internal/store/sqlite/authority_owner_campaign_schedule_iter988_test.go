package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Updating an expired, disabled campaign to a valid future end date must
// evaluate the proposed end date, not the previously persisted one.
func TestOwnerCampaign988ExtendExpiredDisabledCampaign(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000001234")
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, enabled, owner_address, source, metadata, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?, ?, ?)`, "t988", "T988", "Test", "erc20", "0x0000000000000000000000000000000000000001", 18, "1", "0", owner.Hex(), "wallet_registration", "", formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)
	c := domain.Campaign{ID: "c988", Name: "test", TokenID: "t988", Scope: domain.CampaignScopePublic, Enabled: false, EndsAt: &past}
	if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "admin"); err != nil {
		t.Fatal(err)
	}
	c.Enabled = true
	c.EndsAt = &future
	updated, err := s.UpdateOwnerCampaignWithAudit(ctx, owner, c, "admin")
	if err != nil {
		t.Fatalf("valid extension must succeed: %v", err)
	}
	if !updated.Enabled || updated.EndsAt == nil || !updated.EndsAt.After(now) {
		t.Fatalf("unexpected campaign: %+v", updated)
	}
}
