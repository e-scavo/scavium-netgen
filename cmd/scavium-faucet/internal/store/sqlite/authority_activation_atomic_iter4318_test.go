package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// A successful on-chain revalidation must never publish an enabled token if
// the durable audit cannot be written in the same SQLite transaction.
func TestAuthority4318TokenAuditFailureRollsBackActivation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	_, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_authority_audit_4318 BEFORE INSERT ON admin_audit_logs WHEN NEW.action = 'token_enable_authority_revalidated' BEGIN SELECT RAISE(ABORT, 'injected authority audit failure'); END`)
	if err != nil {
		t.Fatal(err)
	}
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("activation succeeded without durable audit")
	}
	token, err := s.GetFaucetToken(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if token.Enabled {
		t.Fatal("activation escaped rolled-back transaction")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action = 'token_enable_authority_revalidated' AND target = ?`, id).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("unexpected authority audit count %d", count)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER reject_authority_audit_4318`); err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	token, err = s.GetFaucetToken(ctx, id)
	if err != nil || !token.Enabled {
		t.Fatalf("retry did not enable token: %+v %v", token, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action = 'token_enable_authority_revalidated' AND target = ?`, id).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("authority audit count %d, want 1", count)
	}
}

// A campaign must remain disabled if its authority audit insert fails.
func TestAuthority4319CampaignAuditFailureRollsBackActivation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "activation-campaign-4319", Name: "Activation", TokenID: id, Scope: domain.CampaignScopePublic, Enabled: false, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_campaign_audit_4319 BEFORE INSERT ON admin_audit_logs WHEN NEW.action = 'campaign_enable_authority_revalidated' BEGIN SELECT RAISE(ABORT, 'injected campaign audit failure'); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
		t.Fatal("campaign activated without audit")
	}
	got, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled {
		t.Fatal("campaign enabled despite rolled-back audit")
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER reject_campaign_audit_4319`); err != nil {
		t.Fatal(err)
	}
	if err := s.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	got, err = s.GetCampaign(ctx, campaign.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("campaign retry failed: %+v %v", got, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_enable_authority_revalidated' AND target=?`, campaign.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("audit count %d, want 1", count)
	}
}
