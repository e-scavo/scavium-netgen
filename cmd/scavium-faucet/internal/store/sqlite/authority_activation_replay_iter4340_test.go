package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAuthority4340CampaignReplayRejectsDisabledToken(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	c := domain.Campaign{ID: "activation-4340", Name: "Replay", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	run := func() error {
		return s.RevalidateAndEnableCampaignKey4330(ctx, c.ID, "operator", rpc, 31337, 2, common.Hash{}, "receipt-4340")
	}
	if err := run(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=0 WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err := run(); err == nil {
		t.Fatal("replay accepted disabled token")
	}
	var receipts, audits int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='campaign' AND request_key='receipt-4340'`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_enable_authority_revalidated' AND target=?`, c.ID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if receipts != 1 || audits != 1 {
		t.Fatalf("duplicate replay receipts=%d audits=%d", receipts, audits)
	}
}
