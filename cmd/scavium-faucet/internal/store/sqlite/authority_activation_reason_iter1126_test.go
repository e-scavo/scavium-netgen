package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// An approved contradictory identity must never be ignored just because its
// reason is not one of the two recognized on-chain verification reasons.
func TestAuthority1126UnrecognizedReasonCannotHideApprovedConflict(t *testing.T) {
	for _, campaign := range []bool{false, true} {
		name := "token"
		if campaign {
			name = "campaign"
		}
		t.Run(name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id, _, owner := setupActivationToken(t, s)
			rpc := activationRPC{owner: owner, chainID: 31337}
			if campaign {
				if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
					t.Fatal(err)
				}
				if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign-1126", Name: "Reason", TokenID: id, Scope: domain.CampaignScopePublic}); err != nil {
					t.Fatal(err)
				}
			}
			_, err := s.db.ExecContext(ctx, `INSERT INTO token_registrations (id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) SELECT 'conflict-1126',token_id,'DIFFERENT',name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,'approved','legacy_import',wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at FROM token_registrations WHERE token_id=? LIMIT 1`, id)
			if err != nil {
				t.Fatal(err)
			}
			if campaign {
				if err := s.RevalidateAndEnableCampaign(ctx, "campaign-1126", "operator", rpc, 31337, 2, common.Hash{}); err == nil {
					t.Fatal("accepted conflicting approved identity with unrecognized reason")
				}
				c, err := s.GetCampaign(ctx, "campaign-1126")
				if err != nil || c.Enabled {
					t.Fatalf("campaign changed: %+v %v", c, err)
				}
			} else {
				if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
					t.Fatal("accepted conflicting approved identity with unrecognized reason")
				}
				token, err := s.GetFaucetToken(ctx, id)
				if err != nil || token.Enabled {
					t.Fatalf("token changed: %+v %v", token, err)
				}
			}
		})
	}
}
