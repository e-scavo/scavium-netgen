package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// A retry after an acknowledged commit must not create another campaign or
// duplicate the creation/disable audit. This does not claim general request-key
// idempotency for mutable update operations.
func TestOwnerCampaign4100PostCommitRetry(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4100", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4100", Name: "first", TokenID: "token4100", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err == nil {
		t.Fatal("duplicate creation accepted")
	}
	if err = s.DisableOwnerCampaignWithAudit(ctx, owner, c.ID, "owner"); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableOwnerCampaignWithAudit(ctx, owner, c.ID, "owner"); err == nil {
		t.Fatal("duplicate disable accepted")
	}
	for _, action := range []string{"campaign_create", "campaign_disable"} {
		var n int
		if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action=?`, c.ID, action).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s audits=%d err=%v", action, n, err)
		}
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns WHERE id=? AND enabled=0`, c.ID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("campaigns=%d err=%v", n, err)
	}
}
