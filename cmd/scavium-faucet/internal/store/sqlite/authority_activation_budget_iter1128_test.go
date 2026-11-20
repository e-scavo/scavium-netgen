package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Approved payout and daily budget snapshots must match the catalog at activation.
func TestAuthority1128ApprovedPayoutSnapshotCannotAuthorizeChangedCatalog(t *testing.T) {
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
					if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign-1128", Name: "Snapshot", TokenID: id, Scope: domain.CampaignScopePublic}); err != nil {
						t.Fatal(err)
					}
				}
				if _, err := s.db.ExecContext(ctx, "UPDATE token_registrations SET "+field+"='999999' WHERE token_id=? AND status='approved'", id); err != nil {
					t.Fatal(err)
				}
				var err error
				if campaign {
					err = s.RevalidateAndEnableCampaign(ctx, "campaign-1128", "operator", rpc, 31337, 2, common.Hash{})
				} else {
					err = s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{})
				}
				if err == nil {
					t.Fatal("accepted approved payout snapshot different from catalog")
				}
				if campaign {
					c, e := s.GetCampaign(ctx, "campaign-1128")
					if e != nil || c.Enabled {
						t.Fatalf("campaign changed: %+v %v", c, e)
					}
				} else {
					tok, e := s.GetFaucetToken(ctx, id)
					if e != nil || tok.Enabled {
						t.Fatalf("token changed: %+v %v", tok, e)
					}
				}
			})
		}
	}
}
