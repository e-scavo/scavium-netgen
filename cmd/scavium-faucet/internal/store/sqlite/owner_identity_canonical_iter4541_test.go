package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwner4541CanonicalIdentityAllMutations(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "tok4541", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "camp4541", Name: "original", TokenID: "tok4541", Scope: domain.CampaignScopePublic, Enabled: true}
	for _, keyed := range []bool{false, true} {
		for _, which := range []string{"campaign_id", "token_id"} {
			bad := c
			if which == "campaign_id" {
				bad.ID = " camp4541 "
			} else {
				bad.TokenID = " tok4541 "
			}
			var err error
			if keyed {
				_, err = s.CreateOwnerCampaignWithAuditKey(ctx, owner, bad, "owner", "create4541"+which)
			} else {
				_, err = s.CreateOwnerCampaignWithAudit(ctx, owner, bad, "owner")
			}
			if err == nil {
				t.Fatalf("create accepted keyed=%v %s", keyed, which)
			}
		}
	}
	created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatal(err)
	}
	for _, keyed := range []bool{false, true} {
		for _, which := range []string{"campaign_id", "token_id"} {
			bad := created
			bad.Name = "updated"
			if which == "campaign_id" {
				bad.ID = " camp4541 "
			} else {
				bad.TokenID = " tok4541 "
			}
			var err error
			if keyed {
				_, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, bad, "owner", formatTime(created.UpdatedAt), "update4541"+which)
			} else {
				_, err = s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, bad, "owner", formatTime(created.UpdatedAt))
			}
			if err == nil {
				t.Fatalf("update accepted keyed=%v %s", keyed, which)
			}
		}
		if keyed {
			err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, " camp4541 ", "owner", "disable4541")
		} else {
			err = s.DisableOwnerCampaignWithAudit(ctx, owner, " camp4541 ", "owner")
		}
		if err == nil {
			t.Fatalf("disable accepted keyed=%v", keyed)
		}
	}
	var name string
	var enabled int
	if err := s.db.QueryRowContext(ctx, `SELECT name,enabled FROM campaigns WHERE id=?`, c.ID).Scan(&name, &enabled); err != nil {
		t.Fatal(err)
	}
	if name != "original" || enabled != 1 {
		t.Fatalf("mutation occurred: %s %d", name, enabled)
	}
	var audits, receipts int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=?`, c.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_request_results WHERE owner_address=?`, owner.Hex()).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if audits != 1 || receipts != 0 {
		t.Fatalf("unexpected audits=%d receipts=%d", audits, receipts)
	}
}
