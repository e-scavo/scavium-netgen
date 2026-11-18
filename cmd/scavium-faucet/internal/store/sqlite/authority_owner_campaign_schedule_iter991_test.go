package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The owner create and update SQL predicates must accept a valid future
// schedule and preserve the exact dates across an audited transaction.
func TestOwnerCampaign991FutureScheduleCreateAndUpdate(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000001234")
	now := time.Now().UTC().Truncate(time.Second)
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, enabled, owner_address, source, metadata, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?, ?, ?)`, "t991", "T991", "Test", "erc20", "0x0000000000000000000000000000000000000001", 18, "1", "0", owner.Hex(), "wallet_registration", "", formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	start := now.Add(2 * time.Hour)
	end := start.Add(time.Hour)
	c := domain.Campaign{ID: "c991", Name: "valid", TokenID: "t991", Scope: domain.CampaignScopePublic, Enabled: true, StartsAt: &start, EndsAt: &end}
	if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, "admin"); err != nil {
		t.Fatalf("create: %v", err)
	}
	end2 := end.Add(time.Hour)
	c.EndsAt = &end2
	if _, err = s.UpdateOwnerCampaignWithAudit(ctx, owner, c, "admin"); err != nil {
		t.Fatalf("update: %v", err)
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Enabled || got.StartsAt == nil || got.EndsAt == nil || !got.StartsAt.Equal(start) || !got.EndsAt.Equal(end2) {
		t.Fatalf("schedule changed: %+v", got)
	}
}
