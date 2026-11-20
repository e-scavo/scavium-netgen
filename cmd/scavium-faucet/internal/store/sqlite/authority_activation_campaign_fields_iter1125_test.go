package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAuthority1125CampaignConflictingFieldsRecover(t *testing.T) {
	for _, field := range []string{"symbol", "name", "decimals", "token_type", "owner_address", "token_address"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id, _, owner := setupActivationToken(t, s)
			rpc := activationRPC{owner: owner, chainID: 31337}
			if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
				t.Fatal(err)
			}
			c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign-1125", Name: "Fields", TokenID: id, Scope: domain.CampaignScopePublic})
			if err != nil {
				t.Fatal(err)
			}
			_, err = s.db.ExecContext(ctx, `INSERT INTO token_registrations (id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) SELECT 'conflict-1125',token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at FROM token_registrations WHERE token_id=? LIMIT 1`, id)
			if err != nil {
				t.Fatal(err)
			}
			value := "CHANGED"
			switch field {
			case "decimals":
				value = "17"
			case "token_type":
				value = "native"
			case "owner_address":
				value = "0x3333333333333333333333333333333333333333"
			case "token_address":
				value = "0x4444444444444444444444444444444444444444"
			}
			if _, err = s.db.ExecContext(ctx, "UPDATE token_registrations SET "+field+"=? WHERE id='conflict-1125'", value); err != nil {
				t.Fatal(err)
			}
			if err = s.RevalidateAndEnableCampaign(ctx, c.ID, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
				t.Fatal("accepted conflicting approval")
			}
			current, err := s.GetCampaign(ctx, c.ID)
			if err != nil || current.Enabled {
				t.Fatalf("mutated on rejection: %+v %v", current, err)
			}
			if _, err = s.db.ExecContext(ctx, "UPDATE token_registrations SET status='rejected',reason='conflict_revoked' WHERE id='conflict-1125'"); err != nil {
				t.Fatal(err)
			}
			if err = s.RevalidateAndEnableCampaign(ctx, c.ID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
				t.Fatalf("valid approval rejected: %v", err)
			}
		})
	}
}
