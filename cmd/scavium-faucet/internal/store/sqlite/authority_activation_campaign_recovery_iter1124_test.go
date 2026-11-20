package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Regression: an invalid second approval must reject activation, but removing
// it must restore the valid campaign activation path (not merely return an SQL error).
func TestAuthority1124CampaignConflictRecovery(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	campaign, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign-1124", Name: "Recovery", TokenID: id, Scope: domain.CampaignScopePublic})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO token_registrations (id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) SELECT 'conflict-1124',token_id,'WRONG',name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at FROM token_registrations WHERE token_id=? LIMIT 1`, id)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("accepted contradictory approval")
	}
	c, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil || c.Enabled {
		t.Fatalf("rejected campaign mutated: %+v %v", c, err)
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE token_registrations SET status='rejected',reason='conflict_revoked' WHERE id='conflict-1124'"); err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatalf("valid campaign activation after revocation: %v", err)
	}
	c, err = s.GetCampaign(ctx, campaign.ID)
	if err != nil || !c.Enabled {
		t.Fatalf("valid campaign not enabled: %+v %v", c, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_enable_authority_revalidated' AND target=?", campaign.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("activation audit count = %d, want 1", count)
	}
}
