package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestOwner4732FallbackRejectsUnenforcedCAS(t *testing.T) {
	ctx := context.Background()
	svc := NewInMemoryAdminService()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	token := TokenRequest{ID: "owner4732", Symbol: "OWN", Name: "Owned", Type: "erc20", Address: "0x3333333333333333333333333333333333333333", Decimals: 18, AmountWei: "100", Enabled: true, OwnerAddress: owner.Hex()}
	if _, err := svc.CreateToken(ctx, token, "actor"); err != nil {
		t.Fatal(err)
	}
	req := CampaignRequest{ID: "camp4732", Name: "Initial", TokenID: token.ID, Scope: "public", Enabled: true}
	if _, err := svc.CreateOwnerCampaign(ctx, owner, req, "actor"); err != nil {
		t.Fatal(err)
	}
	req.Name = "Uncommitted"
	req.ExpectedUpdatedAt = "2026-11-29T00:00:00Z"
	if _, err := svc.UpdateOwnerCampaign(ctx, owner, req.ID, req, "actor"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("CAS without fallback capability: %v", err)
	}
	list, err := svc.ListOwnerCampaigns(ctx, owner, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Name != "Initial" {
		t.Fatalf("CAS mutated campaign: %+v", list)
	}
	req.ExpectedUpdatedAt = ""
	if _, err := svc.UpdateOwnerCampaign(ctx, owner, req.ID, req, "actor"); err != nil {
		t.Fatalf("unversioned update: %v", err)
	}
}

func TestOwner4733CreateRejectsCASVersion(t *testing.T) {
	ctx := context.Background()
	svc := NewInMemoryAdminService()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	req := CampaignRequest{ID: "camp4733", Name: "New", TokenID: "missing", Scope: "public", Enabled: true, ExpectedUpdatedAt: "2026-11-29T00:00:00Z"}
	if _, err := svc.CreateOwnerCampaign(ctx, owner, req, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("fallback creation accepted CAS: %v", err)
	}
}
