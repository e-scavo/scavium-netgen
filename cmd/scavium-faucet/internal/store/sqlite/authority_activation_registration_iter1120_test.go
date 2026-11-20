package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Campaign activation cannot reuse an approval whose registration identity was
// changed after the token was legitimately enabled.
func TestAuthority1120RegistrationIdentityGuardsCampaignActivation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "registration-1120-campaign", Name: "Activation", TokenID: id, Scope: domain.CampaignScopePublic}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE token_registrations SET decimals=17 WHERE token_id=?", id); err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateAndEnableCampaign(ctx, c.ID, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("campaign activated with mismatched approved registration")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || got.Enabled {
		t.Fatalf("campaign mutated: %+v %v", got, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM admin_audit_logs WHERE action='campaign_enable_authority_revalidated' AND target=?", c.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("unexpected activation audit count=%d err=%v", count, err)
	}
}
