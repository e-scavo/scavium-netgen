package admin

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestOwnerHistory3977FallbackAuthority(t *testing.T) {
	ctx := context.Background()
	s := NewInMemoryAdminService()
	owner := common.HexToAddress("0x123")
	other := common.HexToAddress("0x456")
	s.dynamicTokens["source"] = domain.FaucetTokenCatalogEntry{ID: "source", OwnerAddress: owner, Enabled: true}
	s.dynamicTokens["dest"] = domain.FaucetTokenCatalogEntry{ID: "dest", OwnerAddress: owner, Enabled: true}
	req := CampaignRequest{ID: "historical", Name: "original", TokenID: "source", Scope: "public", Enabled: true}
	if _, err := s.CreateOwnerCampaign(ctx, owner, req, "actor"); err != nil {
		t.Fatal(err)
	}
	req.TokenID = "dest"
	req.Name = "changed"
	for _, tc := range []struct {
		holder  common.Address
		enabled bool
		visible int
	}{{other, true, 0}, {owner, false, 1}} {
		s.dynamicTokens["source"] = domain.FaucetTokenCatalogEntry{ID: "source", OwnerAddress: tc.holder, Enabled: tc.enabled}
		if _, err := s.UpdateOwnerCampaign(ctx, owner, req.ID, req, "actor"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("update: %v", err)
		}
		if err := s.DisableOwnerCampaign(ctx, owner, req.ID, "actor"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("disable: %v", err)
		}
		rows, err := s.ListOwnerCampaigns(ctx, owner, 10, 0)
		if err != nil || len(rows) != tc.visible {
			t.Fatalf("owner list: %v %v", rows, err)
		}
		rows, err = s.ListOwnerCampaigns(ctx, other, 10, 0)
		if err != nil || len(rows) != 0 {
			t.Fatalf("other list: %v %v", rows, err)
		}
		rows, err = s.ListCampaigns(ctx, 10, 0)
		if err != nil || len(rows) != 1 || rows[0].Name != "original" || !rows[0].Enabled || rows[0].OwnerAddress != owner {
			t.Fatalf("admin history: %v %v", rows, err)
		}
		audit, err := s.RecentAuditLog(ctx, 10)
		if err != nil || len(audit) != 1 {
			t.Fatalf("audit: %v %v", audit, err)
		}
	}
	s.dynamicTokens["source"] = domain.FaucetTokenCatalogEntry{ID: "source", OwnerAddress: owner, Enabled: true}
	if _, err := s.UpdateOwnerCampaign(ctx, owner, req.ID, req, "actor"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableOwnerCampaign(ctx, owner, req.ID, "actor"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableOwnerCampaign(ctx, owner, req.ID, "actor"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("repeat disable: %v", err)
	}
	audit, err := s.RecentAuditLog(ctx, 10)
	if err != nil || len(audit) != 3 {
		t.Fatalf("audit: %v %v", audit, err)
	}
}
