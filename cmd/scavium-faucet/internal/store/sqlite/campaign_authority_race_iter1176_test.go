package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A campaign edited while its authority RPC is in flight cannot be enabled
// using evidence collected for the previous campaign version.
func TestCampaign1176ConcurrentEditDuringAuthorityInspection(t *testing.T) {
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
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err = first.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "campaign1176", Name: "Before inspection", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err = first.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	changed := false
	racing := activationRPC{owner: owner, chainID: 31337, onCall: func() {
		if changed {
			return
		}
		changed = true
		if _, e := second.db.ExecContext(ctx, `UPDATE campaigns SET name='Changed during RPC',updated_at=? WHERE id=?`, formatTime(time.Now().UTC().Add(time.Second)), campaign.ID); e != nil {
			t.Fatalf("concurrent campaign edit: %v", e)
		}
	}}
	if err = first.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", racing, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("stale campaign version activated")
	}
	got, err := second.GetCampaign(ctx, campaign.ID)
	if err != nil || got.Enabled || got.Name != "Changed during RPC" {
		t.Fatalf("concurrent edit lost: %+v %v", got, err)
	}
	var count int
	if err = first.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_enable_authority_revalidated'`, campaign.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("stale activation audit=%d err=%v", count, err)
	}
	if err = second.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatalf("fresh activation: %v", err)
	}
}
