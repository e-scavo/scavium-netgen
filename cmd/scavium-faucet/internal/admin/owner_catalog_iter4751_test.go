package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwner4751ActiveCampaignRejectsCatalogOwnerTransfer(t *testing.T) {
	ctx := context.Background()
	s := NewInMemoryAdminService()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	other := common.HexToAddress("0x2222222222222222222222222222222222222222")
	token := TokenRequest{ID: "owner-4751", Symbol: "OWN", Name: "Original", Type: string(domain.TokenTypeERC20), Address: "0x3333333333333333333333333333333333333333", Decimals: 18, AmountWei: "100", Enabled: true, OwnerAddress: owner.Hex()}
	if _, err := s.CreateToken(ctx, token, "operator"); err != nil {
		t.Fatal(err)
	}
	camp := CampaignRequest{ID: "campaign-4751", Name: "Owner", TokenID: token.ID, Scope: "public", Enabled: true}
	if _, err := s.CreateOwnerCampaign(ctx, owner, camp, "owner"); err != nil {
		t.Fatal(err)
	}
	token.OwnerAddress = other.Hex()
	if _, err := s.UpdateToken(ctx, token.ID, token, "operator"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("active campaign owner transfer allowed: %v", err)
	}
	rows, err := s.ListTokens(ctx, true, 10, 0)
	if err != nil || len(rows) != 1 || rows[0].OwnerAddress != owner {
		t.Fatalf("owner changed after rejection: %+v %v", rows, err)
	}
	token.OwnerAddress = owner.Hex()
	token.Name = "Safe metadata"
	if _, err := s.UpdateToken(ctx, token.ID, token, "operator"); err != nil {
		t.Fatalf("safe metadata update rejected: %v", err)
	}
	if err := s.DisableOwnerCampaign(ctx, owner, camp.ID, "owner"); err != nil {
		t.Fatal(err)
	}
	token.OwnerAddress = other.Hex()
	if _, err := s.UpdateToken(ctx, token.ID, token, "operator"); err != nil {
		t.Fatalf("owner transfer after deactivation rejected: %v", err)
	}
	if _, err := s.UpdateOwnerCampaign(ctx, owner, camp.ID, camp, "owner"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("former owner retained authority: %v", err)
	}
}

func TestOwner4752ConcurrentOwnerTransferAndCampaignActivation(t *testing.T) {
	ctx := context.Background()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	other := common.HexToAddress("0x2222222222222222222222222222222222222222")
	for i := 0; i < 50; i++ {
		s := NewInMemoryAdminService()
		token := TokenRequest{ID: "owner-4752", Symbol: "OWN", Name: "Original", Type: string(domain.TokenTypeERC20), Address: "0x3333333333333333333333333333333333333333", Decimals: 18, AmountWei: "100", Enabled: true, OwnerAddress: owner.Hex()}
		if _, err := s.CreateToken(ctx, token, "operator"); err != nil {
			t.Fatal(err)
		}
		camp := CampaignRequest{ID: "campaign-4752", Name: "Owner", TokenID: token.ID, Scope: "public", Enabled: true}
		transfer := token
		transfer.OwnerAddress = other.Hex()
		errs := make(chan error, 2)
		go func() { _, err := s.CreateOwnerCampaign(ctx, owner, camp, "owner"); errs <- err }()
		go func() { _, err := s.UpdateToken(ctx, token.ID, transfer, "operator"); errs <- err }()
		first, second := <-errs, <-errs
		if first == nil && second == nil {
			t.Fatalf("both conflicting operations succeeded in round %d", i)
		}
		rows, err := s.ListTokens(ctx, true, 10, 0)
		if err != nil || len(rows) != 1 {
			t.Fatalf("catalog read round %d: %+v %v", i, rows, err)
		}
		campaigns, err := s.ListCampaigns(ctx, 10, 0)
		if err != nil {
			t.Fatal(err)
		}
		if len(campaigns) > 0 && campaigns[0].Enabled && rows[0].OwnerAddress != owner {
			t.Fatalf("active campaign with transferred owner round %d", i)
		}
	}
}
