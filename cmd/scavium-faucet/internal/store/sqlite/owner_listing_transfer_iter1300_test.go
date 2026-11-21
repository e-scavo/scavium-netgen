package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestOwnerListing1300TransferRevokesVisibilityBeforePagination(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000001300")
	next := common.HexToAddress("0x0000000000000000000000000000000000001301")
	now := formatTime(time.Now().UTC())
	for _, id := range []string{"token1300a", "token1300b"} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, id, id, id, owner.Hex(), now, now)
		if err != nil {
			t.Fatal(err)
		}
		_, err = s.CreateOwnerCampaignWithAudit(ctx, owner, domain.Campaign{ID: "campaign" + id, Name: id, TokenID: id, Scope: domain.CampaignScopePublic, Enabled: true}, "actor")
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET owner_address=? WHERE id='token1300a'`, next.Hex())
	if err != nil {
		t.Fatal(err)
	}
	rows, err := s.ListCampaignsByOwner(ctx, owner, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].TokenID != "token1300b" {
		t.Fatalf("stale owner listing or broken pagination: %+v", rows)
	}
	rows, err = s.ListCampaignsByOwner(ctx, owner, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("transferred campaign leaked into next page: %+v", rows)
	}
}

func TestOwnerListing1301RestoredTokenOwnershipRestoresVisibility(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000001302")
	successor := common.HexToAddress("0x0000000000000000000000000000000000001303")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('token1301','T','Token','erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.CreateOwnerCampaignWithAudit(ctx, owner, domain.Campaign{ID: "campaign1301", Name: "campaign", TokenID: "token1301", Scope: domain.CampaignScopePublic, Enabled: true}, "actor")
	if err != nil {
		t.Fatal(err)
	}
	for i, who := range []common.Address{successor, owner} {
		if _, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET owner_address=? WHERE id='token1301'`, who.Hex()); err != nil {
			t.Fatal(err)
		}
		rows, e := s.ListCampaignsByOwner(ctx, owner, 10, 0)
		if e != nil {
			t.Fatal(e)
		}
		want := 0
		if i == 1 {
			want = 1
		}
		if len(rows) != want {
			t.Fatalf("phase %d: got %d campaigns, want %d", i, len(rows), want)
		}
	}
}
