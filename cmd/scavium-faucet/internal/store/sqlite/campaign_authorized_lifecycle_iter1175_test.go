package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The authorized positive path must survive independent administrative handles,
// and revoking the token must atomically revoke its campaign.
func TestCampaign1175AuthorizedCrossHandleActivationAndRevocation(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var path string
	if err := first.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, first)
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "campaign1175", Name: "Authorized lifecycle", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err = first.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err = second.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("disabled token authorized campaign")
	}
	if err = first.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	if err = second.SetCampaignEnabled(ctx, campaign.ID, true); err == nil {
		t.Fatal("generic activation bypassed authority")
	}
	if err = second.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	got, err := first.GetCampaign(ctx, campaign.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("authorized campaign not visible: %+v %v", got, err)
	}
	if err = first.DisableTokenWithAudit(ctx, id, "operator"); err != nil {
		t.Fatal(err)
	}
	got, err = second.GetCampaign(ctx, campaign.ID)
	if err != nil || got.Enabled {
		t.Fatalf("revocation not visible: %+v %v", got, err)
	}
	if err = second.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("revoked token reactivated campaign")
	}
	var activated, disabled int
	if err = first.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_enable_authority_revalidated'`, campaign.ID).Scan(&activated); err != nil {
		t.Fatal(err)
	}
	if err = first.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='token_disable'`, id).Scan(&disabled); err != nil {
		t.Fatal(err)
	}
	if activated != 1 || disabled != 1 {
		t.Fatalf("audit counts: activation=%d disable=%d", activated, disabled)
	}
}
