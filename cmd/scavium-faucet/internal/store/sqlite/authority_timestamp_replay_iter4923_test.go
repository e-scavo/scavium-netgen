package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter4923: replay is bound to the verified token policy, not to an incidental
// updated_at rewrite. Activation itself advances updated_at, and independent
// writers can advance it again without changing the on-chain identity or
// payout policy. A replay must remain idempotent and must not append an audit.
func TestAuthority4923ReplayAcceptsTimestampOnlyAdvance(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	run := func() error {
		return s.RevalidateAndEnableTokenKey4330(ctx, id, "operator", rpc, 31337, 2, common.Hash{}, "token-4923")
	}
	if err := run(); err != nil {
		t.Fatal(err)
	}
	future := time.Now().UTC().Add(10 * time.Minute)
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET updated_at=? WHERE id=?`, formatTime(future), id); err != nil {
		t.Fatal(err)
	}
	if err := run(); err != nil {
		t.Fatalf("timestamp-only replay must remain idempotent: %v", err)
	}
	var audits, receipts int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_enable_authority_revalidated' AND target=?`, id).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='token' AND request_key='token-4923'`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if audits != 1 || receipts != 1 {
		t.Fatalf("timestamp-only replay duplicated durable writes: audits=%d receipts=%d", audits, receipts)
	}
}

// Iter4924: campaign receipt identity is its schedule and policy, not the
// updated_at value written by the successful activation or later bookkeeping.
func TestAuthority4924CampaignReplayAcceptsTimestampOnlyAdvance(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	campaignID := "campaign-4924"
	if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: campaignID, Name: "Timestamp", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	run := func() error {
		return s.RevalidateAndEnableCampaignKey4330(ctx, campaignID, "operator", rpc, 31337, 2, common.Hash{}, "campaign-4924")
	}
	if err := run(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at=? WHERE id=?`, formatTime(now.Add(10*time.Minute)), campaignID); err != nil {
		t.Fatal(err)
	}
	if err := run(); err != nil {
		t.Fatalf("timestamp-only campaign replay must remain idempotent: %v", err)
	}
	var audits, receipts int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_enable_authority_revalidated' AND target=?`, campaignID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='campaign' AND request_key='campaign-4924'`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if audits != 1 || receipts != 1 {
		t.Fatalf("campaign replay duplicated durable writes: audits=%d receipts=%d", audits, receipts)
	}
}
