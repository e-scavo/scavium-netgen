package admin

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestOwner3984TemporalContractAndAudit(t *testing.T) {
	s := NewInMemoryAdminService()
	owner := common.HexToAddress("0x123")
	s.dynamicTokens["source"] = domain.FaucetTokenCatalogEntry{ID: "source", OwnerAddress: owner, Enabled: true}
	ctx := context.Background()
	req := CampaignRequest{ID: "temporal-3984", Name: "window", TokenID: "source", Scope: "public", Enabled: true, StartsAt: "2027-01-02T00:00:00Z", EndsAt: "2027-01-01T00:00:00Z"}
	if _, err := s.CreateOwnerCampaign(ctx, owner, req, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("invalid window accepted: %v", err)
	}
	req.StartsAt = "2027-01-01T00:00:00Z"
	req.EndsAt = "2027-01-02T00:00:00Z"
	if _, err := s.CreateOwnerCampaign(ctx, owner, req, "actor"); err != nil {
		t.Fatal(err)
	}
	req.StartsAt = "2027-01-02T00:00:00Z"
	if _, err := s.UpdateOwnerCampaign(ctx, owner, req.ID, req, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("equal endpoints accepted: %v", err)
	}
	req.StartsAt = "invalid"
	if _, err := s.UpdateOwnerCampaign(ctx, owner, req.ID, req, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("invalid RFC3339 accepted: %v", err)
	}
	rows, err := s.ListOwnerCampaigns(ctx, owner, 10, 0)
	if err != nil || len(rows) != 1 || rows[0].StartsAt == nil || rows[0].StartsAt.Format("2006-01-02") != "2027-01-01" {
		t.Fatalf("window mutated: %v %v", rows, err)
	}
	audit, err := s.RecentAuditLog(ctx, 10)
	if err != nil || len(audit) != 1 {
		t.Fatalf("audit mutated: %v %v", audit, err)
	}
}
