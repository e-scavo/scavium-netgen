package admin

import (
	"context"
	"errors"
	"testing"
)

func TestAdmin4729ActiveCampaignRejectsCatalogTypeMutation(t *testing.T) {
	ctx := context.Background()
	svc := NewInMemoryAdminService()
	token := TokenRequest{ID: "t4729", Symbol: "T", Name: "Token", Type: "native", AmountWei: "1", Enabled: true}
	if _, err := svc.CreateToken(ctx, token, "actor"); err != nil {
		t.Fatal(err)
	}
	campaign := CampaignRequest{ID: "c4729", Name: "Campaign", Scope: "public", TokenID: "t4729", Enabled: true}
	if _, err := svc.CreateCampaign(ctx, campaign, "actor"); err != nil {
		t.Fatal(err)
	}
	token.Type = "erc20"
	token.Address = "0x1111111111111111111111111111111111111111"
	if _, err := svc.UpdateToken(ctx, token.ID, token, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("active campaign token type change: %v", err)
	}
	tokens, err := svc.ListTokens(ctx, true, 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 1 || string(tokens[0].Type) != "native" {
		t.Fatalf("unexpected catalog mutation: %+v", tokens)
	}
	if err := svc.DisableCampaign(ctx, campaign.ID, "actor"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateToken(ctx, token.ID, token, "actor"); err != nil {
		t.Fatalf("inactive campaign type change: %v", err)
	}
	if _, err := svc.UpdateCampaign(ctx, campaign.ID, campaign, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("erc20 reactivation: %v", err)
	}
}

func TestAdmin4730ActiveCampaignRejectsCatalogDisableAndAddressChange(t *testing.T) {
	ctx := context.Background()
	svc := NewInMemoryAdminService()
	token := TokenRequest{ID: "t4730", Symbol: "T", Name: "Token", Type: "native", AmountWei: "1", Enabled: true}
	if _, err := svc.CreateToken(ctx, token, "actor"); err != nil {
		t.Fatal(err)
	}
	campaign := CampaignRequest{ID: "c4730", Name: "Campaign", Scope: "public", TokenID: token.ID, Enabled: true}
	if _, err := svc.CreateCampaign(ctx, campaign, "actor"); err != nil {
		t.Fatal(err)
	}
	token.Enabled = false
	if _, err := svc.UpdateToken(ctx, token.ID, token, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("disable active token: %v", err)
	}
	token.Enabled = true
	token.Address = "0x1111111111111111111111111111111111111111"
	if _, err := svc.UpdateToken(ctx, token.ID, token, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("change active token address: %v", err)
	}
	token.Address = ""
	token.Metadata = "safe metadata update"
	if _, err := svc.UpdateToken(ctx, token.ID, token, "actor"); err != nil {
		t.Fatalf("safe metadata change: %v", err)
	}
}
