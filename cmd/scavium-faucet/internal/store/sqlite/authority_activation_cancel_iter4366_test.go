package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A cancelled caller must not create a durable grant or receipt, even with a valid key.
func TestAuthority4366CancelledKeyedTokenDoesNotCommit(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	id, _, owner := setupActivationToken(t, s)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rpc := activationRPC{owner: owner, chainID: 31337}
	err := s.RevalidateAndEnableTokenKey4330(ctx, id, "operator", rpc, 31337, 2, common.Hash{}, "cancel-4366")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	token, err := s.GetFaucetToken(context.Background(), id)
	if err != nil || token.Enabled {
		t.Fatalf("token changed: %+v %v", token, err)
	}
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='token' AND request_key='cancel-4366'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("receipt: %d %v", n, err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_enable_authority_revalidated' AND target=?`, id).Scan(&n); err != nil || n != 0 {
		t.Fatalf("audit: %d %v", n, err)
	}
	if err := s.RevalidateAndEnableTokenKey4330(context.Background(), id, "operator", rpc, 31337, 2, common.Hash{}, "cancel-4366"); err != nil {
		t.Fatalf("retry: %v", err)
	}
}

func TestAuthority4367CancelledKeyedCampaignDoesNotCommit(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(context.Background(), id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	c := domain.Campaign{ID: "cancel-campaign-4367", Name: "Cancel", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := s.RevalidateAndEnableCampaignKey4330(ctx, c.ID, "operator", rpc, 31337, 2, common.Hash{}, "cancel-4367")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	campaign, err := s.GetCampaign(context.Background(), c.ID)
	if err != nil || campaign.Enabled {
		t.Fatalf("campaign changed: %+v %v", campaign, err)
	}
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='campaign' AND request_key='cancel-4367'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("receipt: %d %v", n, err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_enable_authority_revalidated' AND target=?`, c.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("audit: %d %v", n, err)
	}
	if err := s.RevalidateAndEnableCampaignKey4330(context.Background(), c.ID, "operator", rpc, 31337, 2, common.Hash{}, "cancel-4367"); err != nil {
		t.Fatalf("retry: %v", err)
	}
}
