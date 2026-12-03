package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1412-1413: on-chain token activation and dependent campaign shutdown
// must commit one timestamp with the audit, never separately sampled clocks.
func TestTokenLifecycle1413AuditAndCascadeChronology(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", activationRPC{owner: owner, chainID: 31337}, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	var updated, audited string
	if err := s.db.QueryRowContext(ctx, `SELECT t.updated_at,a.created_at FROM faucet_tokens t JOIN admin_audit_logs a ON a.target=t.id AND a.action='token_enable_authority_revalidated' WHERE t.id=?`, id).Scan(&updated, &audited); err != nil || updated != audited {
		t.Fatalf("activation chronology: %q %q %v", updated, audited, err)
	}
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "lifecycle-1413", Name: "Lifecycle", TokenID: id, Scope: domain.CampaignScopePublic, Enabled: false, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	// Current security contract forbids ordinary disable of a verified token.
	// The independently signed extraordinary path must still preserve the
	// same timestamp for the token, its campaigns and the audit.
	revokeVerifiedCampaign5814(t, s, id, campaign.ID)
	var tokenAt, campaignAt, auditAt string
	if err := s.db.QueryRowContext(ctx, `SELECT t.updated_at,c.updated_at,a.created_at FROM faucet_tokens t JOIN campaigns c ON c.token_id=t.id JOIN admin_audit_logs a ON a.target=t.id AND a.action='token_disable_extraordinary' WHERE t.id=? AND c.id=?`, id, campaign.ID).Scan(&tokenAt, &campaignAt, &auditAt); err != nil || tokenAt != campaignAt || tokenAt != auditAt {
		t.Fatalf("cascade chronology: %q %q %q %v", tokenAt, campaignAt, auditAt, err)
	}
	var tokenEnabled, campaignEnabled int
	if err := s.db.QueryRowContext(ctx, `SELECT t.enabled,c.enabled FROM faucet_tokens t JOIN campaigns c ON c.token_id=t.id WHERE t.id=? AND c.id=?`, id, campaign.ID).Scan(&tokenEnabled, &campaignEnabled); err != nil || tokenEnabled != 0 || campaignEnabled != 0 {
		t.Fatalf("cascade state: %d %d %v", tokenEnabled, campaignEnabled, err)
	}
}
