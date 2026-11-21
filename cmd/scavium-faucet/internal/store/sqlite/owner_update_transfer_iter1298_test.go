package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A transferred token revokes the previous owner's authority over an existing
// campaign, even when the previous owner tries to point it at another token.
func TestOwnerCampaign1298UpdateCannotRepointTransferredCampaign(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000001298")
	successor := common.HexToAddress("0x0000000000000000000000000000000000001299")
	now := formatTime(time.Now().UTC())
	for _, id := range []string{"old1298", "new1298"} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, id, id, id, owner.Hex(), now, now)
		if err != nil {
			t.Fatal(err)
		}
	}
	campaign := domain.Campaign{ID: "campaign1298", Name: "before", TokenID: "old1298", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, campaign, "actor"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET owner_address=? WHERE id='old1298'`, successor.Hex()); err != nil {
		t.Fatal(err)
	}
	campaign.TokenID = "new1298"
	campaign.Name = "after"
	var auditBefore int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=?`, campaign.ID).Scan(&auditBefore); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateOwnerCampaignWithAudit(ctx, owner, campaign, "actor"); err == nil {
		t.Fatal("former owner repointed campaign after original token transfer")
	}
	persisted, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	var auditAfter int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=?`, campaign.ID).Scan(&auditAfter); err != nil {
		t.Fatal(err)
	}
	if auditAfter != auditBefore {
		t.Fatalf("rejected update added audit: before=%d after=%d", auditBefore, auditAfter)
	}
	if persisted.TokenID != "old1298" || persisted.Name != "before" {
		t.Fatalf("unauthorized mutation persisted: %+v", persisted)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET owner_address=? WHERE id='old1298'`, owner.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateOwnerCampaignWithAudit(ctx, owner, campaign, "actor"); err != nil {
		t.Fatalf("valid owner update rejected: %v", err)
	}
}
