package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Revoking a contradictory payout approval restores the legitimate activation path.
func TestAuthority1129ContradictoryPayoutApprovalRevocation(t *testing.T) {
	for _, field := range []string{"amount_wei", "daily_budget_wei"} {
		for _, campaign := range []bool{false, true} {
			name := field + "/token"
			if campaign {
				name = field + "/campaign"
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
					if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign-1129", Name: "Recovery", TokenID: id, Scope: domain.CampaignScopePublic}); err != nil {
						t.Fatal(err)
					}
				}
				_, err := s.db.ExecContext(ctx, `INSERT INTO token_registrations (id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) SELECT 'conflict-1129',token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,'approved','legacy_import',wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at FROM token_registrations WHERE token_id=? LIMIT 1`, id)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = s.db.ExecContext(ctx, "UPDATE token_registrations SET "+field+"='999999' WHERE id='conflict-1129'"); err != nil {
					t.Fatal(err)
				}
				activate := func() error {
					if campaign {
						return s.RevalidateAndEnableCampaign(ctx, "campaign-1129", "operator", rpc, 31337, 2, common.Hash{})
					}
					return s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{})
				}
				if err = activate(); err == nil {
					t.Fatal("contradictory payout approval accepted")
				}
				if _, err = s.db.ExecContext(ctx, "UPDATE token_registrations SET status='rejected' WHERE id='conflict-1129'"); err != nil {
					t.Fatal(err)
				}
				if err = activate(); err != nil {
					t.Fatalf("activation after revocation failed: %v", err)
				}
			})
		}
	}
}
