package admin

import (
	"context"
	"errors"
	"testing"
)

func TestAdmin4726FallbackCampaignTokenAuthority(t *testing.T) {
	ctx := context.Background()
	svc := NewInMemoryAdminService()
	mk := func(id, token string) CampaignRequest {
		return CampaignRequest{ID: id, Name: id, Scope: "public", TokenID: token, Enabled: true}
	}
	token := TokenRequest{ID: "t4726", Symbol: "T", Name: "Token", Type: "native", AmountWei: "1", Enabled: false}
	if _, err := svc.CreateToken(ctx, token, "actor"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateCampaign(ctx, mk("c4726", "t4726"), "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("disabled token activation: %v", err)
	}
	// Iter4970: a disabled catalog token cannot be reactivated through a
	// metadata update. Use a distinct enabled token to exercise campaigns.
	token.Enabled = true
	if _, err := svc.UpdateToken(ctx, "t4726", token, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("unverified token reactivation: %v", err)
	}
	token.ID = "t4726-enabled"
	if _, err := svc.CreateToken(ctx, token, "actor"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateCampaign(ctx, mk("c4726", token.ID), "actor"); err != nil {
		t.Fatal(err)
	}
	if err := svc.DisableCampaign(ctx, "c4726", "actor"); err != nil {
		t.Fatal(err)
	}
	token.Enabled = false
	if _, err := svc.UpdateToken(ctx, token.ID, token, "actor"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateCampaign(ctx, "c4726", mk("c4726", token.ID), "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("disabled token reactivation: %v", err)
	}
	erc := TokenRequest{ID: "erc4727", Symbol: "E", Name: "ERC", Type: "erc20", Address: "0x1111111111111111111111111111111111111111", AmountWei: "1", Enabled: true}
	if _, err := svc.CreateToken(ctx, erc, "actor"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateCampaign(ctx, mk("ercCampaign4727", "erc4727"), "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("erc20 campaign activation: %v", err)
	}
	if _, err := svc.CreateCampaign(ctx, mk("native4726", "native"), "actor"); err != nil {
		t.Fatalf("built-in native campaign: %v", err)
	}
}
