package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A durable receipt cannot replace fresh RPC authority on retry.
func TestAuthority4355CampaignReplayRequiresLiveRPC(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	good := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", good, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	c := domain.Campaign{ID: "campaign-4355", Name: "Replay", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	key := "campaign-4355-key"
	activate := func(rpc activationRPC) error {
		return s.RevalidateAndEnableCampaignKey4330(ctx, c.ID, "operator", rpc, 31337, 2, common.Hash{}, key)
	}
	if err := activate(good); err != nil {
		t.Fatal(err)
	}
	if err := activate(activationRPC{owner: owner, chainID: 31337, fail: true}); err == nil {
		t.Fatal("RPC failure replay accepted")
	}
	if err := activate(activationRPC{owner: common.HexToAddress("0x3333333333333333333333333333333333333333"), chainID: 31337}); err == nil {
		t.Fatal("revoked authority replay accepted")
	}
	if err := activate(good); err != nil {
		t.Fatalf("valid replay: %v", err)
	}
	var receipts, audits int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='campaign' AND request_key=?", key).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_enable_authority_revalidated' AND target=?", c.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if receipts != 1 || audits != 1 {
		t.Fatalf("receipts=%d audits=%d", receipts, audits)
	}
}

func TestAuthority4356CampaignReplayRejectsOtherTarget(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for _, cid := range []string{"campaign-4356-a", "campaign-4356-b"} {
		c := domain.Campaign{ID: cid, Name: cid, TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
		if _, err := s.CreateCampaign(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	key := "campaign-4356-key"
	if err := s.RevalidateAndEnableCampaignKey4330(ctx, "campaign-4356-a", "operator", rpc, 31337, 2, common.Hash{}, key); err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateAndEnableCampaignKey4330(ctx, "campaign-4356-b", "operator", rpc, 31337, 2, common.Hash{}, key); !errors.Is(err, ErrVerifiedActivationKeyConflict4330) {
		t.Fatalf("expected conflict: %v", err)
	}
	var enabled bool
	if err := s.db.QueryRowContext(ctx, "SELECT enabled FROM campaigns WHERE id='campaign-4356-b'").Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if enabled {
		t.Fatal("second campaign enabled with reused key")
	}
}
