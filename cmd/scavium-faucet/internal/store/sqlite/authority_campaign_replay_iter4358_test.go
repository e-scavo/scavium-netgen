package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAuthority4358CampaignReplayRejectsChangedSchedule(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	end := now.Add(24 * time.Hour)
	c := domain.Campaign{ID: "activation-4358", Name: "Replay", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now, EndsAt: &end}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	run := func() error {
		return s.RevalidateAndEnableCampaignKey4330(ctx, c.ID, "operator", rpc, 31337, 2, common.Hash{}, "receipt-4358")
	}
	if err := run(); err != nil {
		t.Fatal(err)
	}
	// Change the persisted schedule without touching the old receipt.
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET ends_at=? WHERE id=?`, formatTime(end.Add(24*time.Hour)), c.ID); err != nil {
		t.Fatal(err)
	}
	if err := run(); err == nil || !strings.Contains(err.Error(), "changed since receipt") {
		t.Fatalf("stale schedule replay: %v", err)
	}
	var receipts, audits int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='campaign' AND request_key='receipt-4358'`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_enable_authority_revalidated' AND target=?`, c.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if receipts != 1 || audits != 1 {
		t.Fatalf("receipts=%d audits=%d", receipts, audits)
	}
}
