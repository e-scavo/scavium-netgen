package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestOwnerCampaign1400CreationUsesServerChronology(t *testing.T) {
	for _, delta := range []time.Duration{-365 * 24 * time.Hour, 365 * 24 * time.Hour} {
		t.Run(delta.String(), func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			owner := common.HexToAddress("0x0000000000000000000000000000000000001400")
			now := time.Now().UTC()
			_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('t1400','T1400','Test','erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, owner.Hex(), formatTime(now), formatTime(now))
			if err != nil {
				t.Fatal(err)
			}
			forged := now.Add(delta)
			c := domain.Campaign{ID: "c1400", Name: "test", TokenID: "t1400", Scope: domain.CampaignScopePublic, CreatedAt: forged, UpdatedAt: forged}
			before := time.Now().UTC().Add(-time.Second)
			got, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
			if err != nil {
				t.Fatal(err)
			}
			if got.CreatedAt.Before(before) || got.CreatedAt.After(time.Now().UTC().Add(time.Second)) {
				t.Fatalf("accepted forged creation timestamp: %v", got.CreatedAt)
			}
			if !got.CreatedAt.Equal(got.UpdatedAt) {
				t.Fatalf("creation timestamp mismatch: %v %v", got.CreatedAt, got.UpdatedAt)
			}
		})
	}
}
