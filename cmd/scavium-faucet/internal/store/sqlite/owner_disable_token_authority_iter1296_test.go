package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// A former token owner must not disable a campaign after token ownership changes.
// The authorization predicate must be evaluated in the same SQL write.
func TestOwnerCampaign1296DisableRejectsTransferredToken(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000001296")
	successor := common.HexToAddress("0x0000000000000000000000000000000000001297")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('t1296','T1296','Test','erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "c1296", Name: "original", TokenID: "t1296", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, "actor"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		owner   string
		enabled int
	}{
		{"transferred", successor.Hex(), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET owner_address=?,enabled=? WHERE id='t1296'`, tc.owner, tc.enabled); err != nil {
				t.Fatal(err)
			}
			if err = s.DisableOwnerCampaignWithAudit(ctx, owner, c.ID, "actor"); err == nil {
				t.Fatal("stale owner disabled campaign")
			}
			got, e := s.GetCampaign(ctx, c.ID)
			if e != nil {
				t.Fatal(e)
			}
			if !got.Enabled {
				t.Fatal("campaign disabled despite stale token authority")
			}
		})
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET owner_address=?,enabled=1 WHERE id='t1296'`, owner.Hex()); err != nil {
		t.Fatal(err)
	}
	// Revocation prevents new owner creations/updates, but an existing campaign
	// may still be disabled by its legitimate owner as a risk-reducing action.
	if _, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=0 WHERE id='t1296'`); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableOwnerCampaignWithAudit(ctx, owner, c.ID, "actor"); err != nil {
		t.Fatalf("legitimate owner should be able to disable inactive-token campaign: %v", err)
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || got.Enabled {
		t.Fatalf("campaign not disabled by legitimate owner: %+v %v", got, err)
	}
}
