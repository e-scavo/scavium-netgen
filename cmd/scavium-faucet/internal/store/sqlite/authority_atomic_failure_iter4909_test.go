package sqlite

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter4909: a verified grant is not durable unless both its audit and its
// idempotency receipt commit. A failed transaction must leave the key reusable.
func TestAuthority4909VerifiedCampaignAtomicFailureRecovery(t *testing.T) {
	for _, fault := range []string{"audit", "receipt"} {
		t.Run(fault, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id, _, owner := setupActivationToken(t, s)
			rpc := activationRPC{owner: owner, chainID: 31337}
			if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC()
			campaign := domain.Campaign{ID: "activation-4909-" + fault, Name: "Atomic", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
			if _, err := s.CreateCampaign(ctx, campaign); err != nil {
				t.Fatal(err)
			}
			key := "verified-4909-" + fault
			trigger := "CREATE TRIGGER fail4909 BEFORE INSERT ON admin_verified_activation_results WHEN NEW.kind='campaign' BEGIN SELECT RAISE(ABORT,'receipt unavailable'); END"
			if fault == "audit" {
				trigger = "CREATE TRIGGER fail4909 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='campaign_enable_authority_revalidated' BEGIN SELECT RAISE(ABORT,'audit unavailable'); END"
			}
			if _, err := s.db.ExecContext(ctx, trigger); err != nil {
				t.Fatal(err)
			}
			run := func() error {
				return s.RevalidateAndEnableCampaignKey4330(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}, key)
			}
			if err := run(); err == nil {
				t.Fatal("fault accepted verified activation")
			}
			got, err := s.GetCampaign(ctx, campaign.ID)
			if err != nil || got.Enabled {
				t.Fatalf("partial grant: %+v %v", got, err)
			}
			var count int
			for _, query := range []string{
				"SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='campaign' AND request_key=?",
				"SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_enable_authority_revalidated' AND target=?",
			} {
				arg := key
				// Use the correct binding for each table, without relying on row order.
				if len(query) > 0 && query[0:6] == "SELECT" && strings.Contains(query, "admin_audit_logs") {
					arg = campaign.ID
				}
				if err := s.db.QueryRowContext(ctx, query, arg).Scan(&count); err != nil {
					t.Fatal(err)
				}
				if count != 0 {
					t.Fatal(fmt.Sprintf("failed grant persisted %d rows: %s", count, query))
				}
			}
			if _, err := s.db.ExecContext(ctx, "DROP TRIGGER fail4909"); err != nil {
				t.Fatal(err)
			}
			if err := run(); err != nil {
				t.Fatalf("retry after rollback: %v", err)
			}
			if err := run(); err != nil {
				t.Fatalf("replay: %v", err)
			}
			got, err = s.GetCampaign(ctx, campaign.ID)
			if err != nil || !got.Enabled {
				t.Fatalf("grant missing: %+v %v", got, err)
			}
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='campaign' AND request_key=?", key).Scan(&count); err != nil || count != 1 {
				t.Fatalf("receipts=%d err=%v", count, err)
			}
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_enable_authority_revalidated' AND target=?", campaign.ID).Scan(&count); err != nil || count != 1 {
				t.Fatalf("audits=%d err=%v", count, err)
			}
		})
	}
}

// Iter4910: token grants have the same all-or-nothing guarantee as campaign
// grants. In particular, a failed receipt insert cannot leave a usable token.
func TestAuthority4910VerifiedTokenAtomicFailureRecovery(t *testing.T) {
	for _, fault := range []string{"audit", "receipt"} {
		t.Run(fault, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id, _, owner := setupActivationToken(t, s)
			rpc := activationRPC{owner: owner, chainID: 31337}
			key := "verified-4910-" + fault
			trigger := "CREATE TRIGGER fail4910 BEFORE INSERT ON admin_verified_activation_results WHEN NEW.kind='token' BEGIN SELECT RAISE(ABORT,'receipt unavailable'); END"
			if fault == "audit" {
				trigger = "CREATE TRIGGER fail4910 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='token_enable_authority_revalidated' BEGIN SELECT RAISE(ABORT,'audit unavailable'); END"
			}
			if _, err := s.db.ExecContext(ctx, trigger); err != nil {
				t.Fatal(err)
			}
			run := func() error {
				return s.RevalidateAndEnableTokenKey4330(ctx, id, "operator", rpc, 31337, 2, common.Hash{}, key)
			}
			if err := run(); err == nil {
				t.Fatal("fault accepted verified token grant")
			}
			token, err := s.GetFaucetToken(ctx, id)
			if err != nil || token.Enabled {
				t.Fatalf("partial grant: %+v %v", token, err)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='token' AND request_key=?", key).Scan(&count); err != nil || count != 0 {
				t.Fatalf("receipt count=%d err=%v", count, err)
			}
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_enable_authority_revalidated' AND target=?", id).Scan(&count); err != nil || count != 0 {
				t.Fatalf("audit count=%d err=%v", count, err)
			}
			if _, err := s.db.ExecContext(ctx, "DROP TRIGGER fail4910"); err != nil {
				t.Fatal(err)
			}
			if err := run(); err != nil {
				t.Fatalf("retry: %v", err)
			}
			if err := run(); err != nil {
				t.Fatalf("replay: %v", err)
			}
			token, err = s.GetFaucetToken(ctx, id)
			if err != nil || !token.Enabled {
				t.Fatalf("grant missing: %+v %v", token, err)
			}
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='token' AND request_key=?", key).Scan(&count); err != nil || count != 1 {
				t.Fatalf("receipt count=%d err=%v", count, err)
			}
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_enable_authority_revalidated' AND target=?", id).Scan(&count); err != nil || count != 1 {
				t.Fatalf("audit count=%d err=%v", count, err)
			}
		})
	}
}
