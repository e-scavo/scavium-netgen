package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Iter4927: a durable receipt cannot substitute for a registration whose
// verified approval was subsequently revoked. This holds for both token and
// campaign replays, even when the catalog entry remains enabled.
func TestAuthority4927ReplayRejectsRevokedRegistration(t *testing.T) {
	for _, kind := range []string{"token", "campaign"} {
		t.Run(kind, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id, _, owner := setupActivationToken(t, s)
			rpc := activationRPC{owner: owner, chainID: 31337}
			if err := s.RevalidateAndEnableTokenKey4330(ctx, id, "operator", rpc, 31337, 2, common.Hash{}, "registration-token-4927"); err != nil {
				t.Fatal(err)
			}
			campaignID := "registration-campaign-4927"
			if kind == "campaign" {
				now := time.Now().UTC()
				if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: campaignID, Name: "Registration", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
					t.Fatal(err)
				}
				if err := s.RevalidateAndEnableCampaignKey4330(ctx, campaignID, "operator", rpc, 31337, 2, common.Hash{}, "registration-campaign-4927"); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE token_registrations SET status='rejected', reason='revoked' WHERE token_id=? AND status='approved'", id); err != nil {
				t.Fatal(err)
			}
			var err error
			if kind == "token" {
				err = s.RevalidateAndEnableTokenKey4330(ctx, id, "operator", rpc, 31337, 2, common.Hash{}, "registration-token-4927")
			} else {
				err = s.RevalidateAndEnableCampaignKey4330(ctx, campaignID, "operator", rpc, 31337, 2, common.Hash{}, "registration-campaign-4927")
			}
			if err == nil {
				t.Fatal("durable activation receipt bypassed revoked registration")
			}
		})
	}
}

// Iter4929: a conflicting approved registration invalidates an otherwise
// unchanged receipt; removing the conflict restores safe idempotent replay.
func TestAuthority4929ReplayRejectsConflictingApproval(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	key := "registration-conflict-4929"
	run := func() error {
		return s.RevalidateAndEnableTokenKey4330(ctx, id, "operator", rpc, 31337, 2, common.Hash{}, key)
	}
	if err := run(); err != nil {
		t.Fatal(err)
	}
	// Mutate the already approved registration to represent a contradictory
	// authority identity. The catalog itself and the receipt remain unchanged.
	if _, err := s.db.ExecContext(ctx, "UPDATE token_registrations SET owner_address=? WHERE token_id=? AND status='approved'", common.HexToAddress("0x3333333333333333333333333333333333333333").Hex(), id); err != nil {
		t.Fatal(err)
	}
	if err := run(); err == nil {
		t.Fatal("replay accepted conflicting approval")
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE token_registrations SET owner_address=? WHERE token_id=? AND status='approved'", owner.Hex(), id); err != nil {
		t.Fatal(err)
	}
	if err := run(); err != nil {
		t.Fatalf("restored approval should permit idempotent replay: %v", err)
	}
	var audits int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_enable_authority_revalidated' AND target=?", id).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if audits != 1 {
		t.Fatalf("duplicate activation audit: %d", audits)
	}
}
