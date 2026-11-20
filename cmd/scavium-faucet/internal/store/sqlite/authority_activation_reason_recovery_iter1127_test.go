package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Rejecting a conflicting approved registration must not permanently prevent
// activation once the contradictory registration is revoked.
func TestAuthority1127UnrecognizedReasonConflictRevocationRecovery(t *testing.T) {
	for _, campaign := range []bool{false, true} {
		name := "token"
		if campaign {
			name = "campaign"
		}
		t.Run(name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id, _, owner := setupActivationToken(t, s)
			rpc := activationRPC{owner: owner, chainID: 31337}
			if campaign {
				if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
					t.Fatal(err)
				}
				if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign-1127", Name: "Recovery", TokenID: id, Scope: domain.CampaignScopePublic}); err != nil {
					t.Fatal(err)
				}
			}
			_, err := s.db.ExecContext(ctx, `INSERT INTO token_registrations (id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) SELECT 'conflict-1127',token_id,'WRONG',name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,'approved','imported',wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at FROM token_registrations WHERE token_id=? LIMIT 1`, id)
			if err != nil {
				t.Fatal(err)
			}
			activate := func() error {
				if campaign {
					return s.RevalidateAndEnableCampaign(ctx, "campaign-1127", "operator", rpc, 31337, 2, common.Hash{})
				}
				return s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{})
			}
			if err := activate(); err == nil {
				t.Fatal("conflicting approval was accepted")
			}
			action := "token_enable_authority_revalidated"
			target := id
			if campaign {
				action = "campaign_enable_authority_revalidated"
				target = "campaign-1127"
			}
			count := func() int {
				var n int
				if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target=?", action, target).Scan(&n); err != nil {
					t.Fatal(err)
				}
				return n
			}
			expected := 0
			if campaign {
				expected = 0
			} // token activation uses a different target and action
			if n := count(); n != expected {
				t.Fatalf("audit persisted on rejection: %d", n)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE token_registrations SET status='rejected',reason='revoked' WHERE id='conflict-1127'"); err != nil {
				t.Fatal(err)
			}
			if err := activate(); err != nil {
				t.Fatalf("valid activation after revocation rejected: %v", err)
			}
			if n := count(); n != 1 {
				t.Fatalf("expected exactly one successful activation audit, got %d", n)
			}
		})
	}
}
