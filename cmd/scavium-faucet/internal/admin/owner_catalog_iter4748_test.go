package admin

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwner4748ERC20CampaignAllowsSafeCatalogMetadataUpdate(t *testing.T) {
	ctx := context.Background()
	s := NewInMemoryAdminService()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	req := TokenRequest{ID: "owner-4748", Symbol: "OWN", Name: "Original", Type: string(domain.TokenTypeERC20), Address: "0x3333333333333333333333333333333333333333", Decimals: 18, AmountWei: "100", Enabled: true, OwnerAddress: owner.Hex()}
	if _, err := s.CreateToken(ctx, req, "operator"); err != nil {
		t.Fatal(err)
	}
	campaign := CampaignRequest{ID: "campaign-4748", Name: "Owner", TokenID: req.ID, Scope: "public", Enabled: true}
	if _, err := s.CreateOwnerCampaign(ctx, owner, campaign, "owner"); err != nil {
		t.Fatal(err)
	}
	req.Name = "Updated metadata"
	updated, err := s.UpdateToken(ctx, req.ID, req, "operator")
	if err != nil {
		t.Fatalf("safe ERC20 metadata update rejected: %v", err)
	}
	if updated.Name != req.Name {
		t.Fatalf("metadata not updated: %+v", updated)
	}
	req.Enabled = false
	if _, err := s.UpdateToken(ctx, req.ID, req, "operator"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("active owner token disabled: %v", err)
	}
	req.Enabled = true
	req.Address = "0x4444444444444444444444444444444444444444"
	if _, err := s.UpdateToken(ctx, req.ID, req, "operator"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("active owner token address changed: %v", err)
	}
	req.Address = "0x3333333333333333333333333333333333333333"
	if err := s.DisableOwnerCampaign(ctx, owner, campaign.ID, "owner"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableToken(ctx, req.ID, "operator"); err != nil {
		t.Fatalf("disabled campaign must permit token revocation: %v", err)
	}
	if _, err := s.UpdateOwnerCampaign(ctx, owner, campaign.ID, campaign, "owner"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("revoked token permitted owner reactivation: %v", err)
	}
}

func TestOwner4749ERC20CampaignConcurrentMetadataAndRevocation(t *testing.T) {
	ctx := context.Background()
	s := NewInMemoryAdminService()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	req := TokenRequest{ID: "owner-4749", Symbol: "OWN", Name: "Owner", Type: string(domain.TokenTypeERC20), Address: "0x3333333333333333333333333333333333333333", Decimals: 18, AmountWei: "100", Enabled: true, OwnerAddress: owner.Hex()}
	if _, err := s.CreateToken(ctx, req, "operator"); err != nil {
		t.Fatal(err)
	}
	campaign := CampaignRequest{ID: "campaign-4749", Name: "Owner", TokenID: req.ID, Scope: "public", Enabled: true}
	if _, err := s.CreateOwnerCampaign(ctx, owner, campaign, "owner"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 30; i++ {
		var wg sync.WaitGroup
		wg.Add(2)
		errs := make([]error, 2)
		go func() {
			defer wg.Done()
			r := req
			r.Name = "Metadata"
			_, errs[0] = s.UpdateToken(ctx, req.ID, r, "operator")
		}()
		go func() { defer wg.Done(); errs[1] = s.DisableToken(ctx, req.ID, "operator") }()
		wg.Wait()
		if errs[0] != nil {
			t.Fatalf("safe metadata update %d: %v", i, errs[0])
		}
		if !errors.Is(errs[1], ErrInvalidCampaign) {
			t.Fatalf("revocation while active %d: %v", i, errs[1])
		}
		rows, err := s.ListTokens(ctx, true, 10, 0)
		if err != nil || len(rows) != 1 || !rows[0].Enabled {
			t.Fatalf("catalog state %d: %+v %v", i, rows, err)
		}
	}
}
