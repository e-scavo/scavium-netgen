package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

// A limited owner listing must first filter by the current token owner and
// then select the chronologically latest campaigns at nanosecond precision.
func TestOwnerCampaign1806NanosecondPaginationAndIsolation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	other := common.HexToAddress("0x2222222222222222222222222222222222222222")
	for _, tc := range []struct {
		id      string
		address common.Address
	}{
		{"token1806_owner", owner}, {"token1806_other", other},
	} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','','2026-11-22T10:00:00Z','2026-11-22T10:00:00Z')`, tc.id, tc.id, tc.id, tc.address.Hex())
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		id, token string
		owner     common.Address
		stamp     string
	}{
		{"owner1806_z_early", "token1806_owner", owner, "2026-11-22T10:00:00.000000001Z"},
		{"owner1806_a_middle", "token1806_owner", owner, "2026-11-22T11:00:00.000000002+01:00"},
		{"owner1806_b_latest", "token1806_owner", owner, "2026-11-22T10:00:00.000000003Z"},
		{"owner1806_other", "token1806_other", other, "2026-11-22T10:00:00.000000004Z"},
	} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO campaigns(id,name,token_id,scope,budget_wei,enabled,owner_address,created_at,updated_at) VALUES (?,?,?,'public','1',0,?,?,?)`, tc.id, tc.id, tc.token, tc.owner.Hex(), tc.stamp, tc.stamp)
		if err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListCampaignsByOwner(ctx, owner, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "owner1806_b_latest" || got[1].ID != "owner1806_a_middle" {
		t.Fatalf("wrong owner campaign chronology/isolation: %+v", got)
	}
	got, err = s.ListCampaignsByOwner(ctx, owner, 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "owner1806_z_early" {
		t.Fatalf("wrong owner campaign offset: %+v", got)
	}
}
