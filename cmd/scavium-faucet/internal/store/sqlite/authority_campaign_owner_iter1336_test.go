package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAuthority1336RejectsCampaignOwnedByOtherWallet(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign-1336", Name: "Owner", TokenID: id, Scope: domain.CampaignScopePublic})
	if err != nil {
		t.Fatal(err)
	}
	other := common.HexToAddress("0x3333333333333333333333333333333333333333")
	if _, err = s.db.ExecContext(ctx, "UPDATE campaigns SET owner_address=? WHERE id=?", other.Hex(), c.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.RevalidateAndEnableCampaign(ctx, c.ID, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("accepted foreign campaign owner")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || got.Enabled {
		t.Fatalf("campaign mutated: %+v %v", got, err)
	}
	if _, err = s.db.ExecContext(ctx, "UPDATE campaigns SET owner_address=? WHERE id=?", owner.Hex(), c.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.RevalidateAndEnableCampaign(ctx, c.ID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatalf("valid owner rejected: %v", err)
	}
}

// The owner may change after the initial read but before authority RPC returns.
// The conditional UPDATE must enforce the owner relationship again in SQLite.
func TestAuthority1337RejectsCampaignOwnerSwapDuringRPC(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	base := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", base, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign-1337", Name: "Race", TokenID: id, Scope: domain.CampaignScopePublic, OwnerAddress: owner})
	if err != nil {
		t.Fatal(err)
	}
	other := common.HexToAddress("0x4444444444444444444444444444444444444444")
	changed := false
	rpc := activationRPC{owner: owner, chainID: 31337, onCall: func() {
		if changed {
			return
		}
		changed = true
		if _, err := s.db.ExecContext(ctx, "UPDATE campaigns SET owner_address=? WHERE id=?", other.Hex(), c.ID); err != nil {
			t.Errorf("swap: %v", err)
		}
	}}
	if err = s.RevalidateAndEnableCampaign(ctx, c.ID, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("accepted changed campaign owner")
	}
	if !changed {
		t.Fatal("RPC did not exercise ownership change")
	}
	var enabled, audits int
	if err = s.db.QueryRowContext(ctx, "SELECT enabled FROM campaigns WHERE id=?", c.ID).Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_enable_authority_revalidated' AND target=?", c.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if enabled != 0 || audits != 0 {
		t.Fatalf("mutation after rejection: enabled=%d audit=%d", enabled, audits)
	}
	if _, err = s.db.ExecContext(ctx, "UPDATE campaigns SET owner_address=? WHERE id=?", owner.Hex(), c.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.RevalidateAndEnableCampaign(ctx, c.ID, "operator", base, 31337, 2, common.Hash{}); err != nil {
		t.Fatalf("valid recovery: %v", err)
	}
}
