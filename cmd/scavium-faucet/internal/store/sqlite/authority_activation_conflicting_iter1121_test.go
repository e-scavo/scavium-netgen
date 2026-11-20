package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// A second contradictory approval must not be hidden by an earlier valid approval.
func TestAuthority1121ConflictingApprovedRegistrationsFailClosed(t *testing.T) {
	for _, campaign := range []bool{false, true} {
		t.Run(map[bool]string{false: "token", true: "campaign"}[campaign], func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id, _, owner := setupActivationToken(t, s)
			rpc := activationRPC{owner: owner, chainID: 31337}
			if campaign {
				if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
					t.Fatal(err)
				}
				if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: "conflict-1121", Name: "Conflict", TokenID: id, Scope: domain.CampaignScopePublic}); err != nil {
					t.Fatal(err)
				}
			}
			_, err := s.db.ExecContext(ctx, `INSERT INTO token_registrations (id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) SELECT 'conflicting-1121',token_id,'WRONG',name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at FROM token_registrations WHERE token_id=? LIMIT 1`, id)
			if err != nil {
				t.Fatal(err)
			}
			if campaign {
				if err := s.RevalidateAndEnableCampaign(ctx, "conflict-1121", "operator", rpc, 31337, 2, common.Hash{}); err == nil {
					t.Fatal("campaign activated with conflicting approved registration")
				}
				c, err := s.GetCampaign(ctx, "conflict-1121")
				if err != nil || c.Enabled {
					t.Fatalf("campaign changed: %+v %v", c, err)
				}
			} else {
				if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
					t.Fatal("token activated with conflicting approved registration")
				}
				token, err := s.GetFaucetToken(ctx, id)
				if err != nil || token.Enabled {
					t.Fatalf("token changed: %+v %v", token, err)
				}
			}
		})
	}
}
