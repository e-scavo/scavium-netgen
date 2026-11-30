package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter4932: both resource types must enforce registration revocation and
// restoration across token and campaign resources without duplicate grants.
func TestAuthority4932RegistrationReplayRevocationRestoration(t *testing.T) {
	for _, kind := range []string{"token", "campaign"} {
		t.Run(kind, func(t *testing.T) {
			s := openTempStore(t)
			ctx := context.Background()
			id, _, owner := setupActivationToken(t, s)
			rpc := activationRPC{owner: owner, chainID: 31337}
			target := id
			key := "registration-reopen-token-4932"
			if kind == "campaign" {
				if err := s.RevalidateAndEnableTokenKey4330(ctx, id, "operator", rpc, 31337, 2, common.Hash{}, "setup-token-4932"); err != nil {
					t.Fatal(err)
				}
				target = "registration-reopen-campaign-4932"
				key = "registration-reopen-campaign-key-4932"
				now := time.Now().UTC()
				if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: target, Name: "Reopen", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
					t.Fatal(err)
				}
			}
			activate := func() error {
				if kind == "token" {
					return s.RevalidateAndEnableTokenKey4330(ctx, target, "operator", rpc, 31337, 2, common.Hash{}, key)
				}
				return s.RevalidateAndEnableCampaignKey4330(ctx, target, "operator", rpc, 31337, 2, common.Hash{}, key)
			}
			if err := activate(); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE token_registrations SET status='rejected', reason='revoked' WHERE token_id=? AND status='approved'", id); err != nil {
				t.Fatal(err)
			}
			if err := activate(); err == nil {
				t.Fatal("revoked approval accepted on original connection")
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE token_registrations SET status='approved', reason='verified_owner_onchain' WHERE token_id=? AND status='rejected'", id); err != nil {
				t.Fatal(err)
			}
			if err := activate(); err != nil {
				t.Fatalf("restored approval replay failed: %v", err)
			}
			var audits int
			action := "token_enable_authority_revalidated"
			if kind == "campaign" {
				action = "campaign_enable_authority_revalidated"
			}
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target=?", action, target).Scan(&audits); err != nil {
				t.Fatal(err)
			}
			if audits != 1 {
				t.Fatalf("audit count %d", audits)
			}
		})
	}
}

// Iter4933: conflicting approved registrations invalidate campaign receipts,
// even though the campaign, catalog token and RPC authority remain unchanged.
func TestAuthority4933CampaignReplayConflictingApproval(t *testing.T) {
	s := openTempStore(t)
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableTokenKey4330(ctx, id, "operator", rpc, 31337, 2, common.Hash{}, "setup-token-4933"); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	campaignID := "registration-conflict-campaign-4933"
	if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: campaignID, Name: "Conflict", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	key := "registration-conflict-campaign-key-4933"
	run := func() error {
		return s.RevalidateAndEnableCampaignKey4330(ctx, campaignID, "operator", rpc, 31337, 2, common.Hash{}, key)
	}
	if err := run(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE token_registrations SET owner_address=? WHERE token_id=? AND status='approved'", common.HexToAddress("0x3333333333333333333333333333333333333333").Hex(), id); err != nil {
		t.Fatal(err)
	}
	if err := run(); err == nil {
		t.Fatal("campaign receipt bypassed conflicting approval")
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE token_registrations SET owner_address=? WHERE token_id=? AND status='approved'", owner.Hex(), id); err != nil {
		t.Fatal(err)
	}
	if err := run(); err != nil {
		t.Fatalf("restored approval replay failed: %v", err)
	}
	var audits int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_enable_authority_revalidated' AND target=?", campaignID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if audits != 1 {
		t.Fatalf("campaign activation audits: %d", audits)
	}
}
