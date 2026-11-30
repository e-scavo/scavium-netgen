package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter4936-4938: a durable receipt cannot carry a registration approval across
// a database restart. Revocation, conflicting approval and restoration must be
// evaluated by the new process against the live registration, not a cached
// snapshot, for both token and campaign grants.
func TestAuthority4936ReopenRegistrationAuthorityLifecycle(t *testing.T) {
	for _, kind := range []string{"token", "campaign"} {
		t.Run(kind, func(t *testing.T) {
			ctx := context.Background()
			writer := openTempStore(t)
			tokenID, _, owner := setupActivationToken(t, writer)
			rpc := activationRPC{owner: owner, chainID: 31337}
			target, key := tokenID, "reopen-registration-token-4936"
			if kind == "campaign" {
				if err := writer.RevalidateAndEnableTokenKey4330(ctx, tokenID, "operator", rpc, 31337, 2, common.Hash{}, "setup-token-4936"); err != nil {
					t.Fatal(err)
				}
				target, key = "reopen-registration-campaign-4936", "reopen-registration-campaign-key-4936"
				now := time.Now().UTC()
				if _, err := writer.CreateCampaign(ctx, domain.Campaign{ID: target, Name: "Reopen registration", TokenID: tokenID, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
					t.Fatal(err)
				}
			}
			activate := func(s *Store) error {
				if kind == "token" {
					return s.RevalidateAndEnableTokenKey4330(ctx, target, "operator", rpc, 31337, 2, common.Hash{}, key)
				}
				return s.RevalidateAndEnableCampaignKey4330(ctx, target, "operator", rpc, 31337, 2, common.Hash{}, key)
			}
			if err := activate(writer); err != nil {
				t.Fatal(err)
			}
			var seq, name, path string
			if err := writer.db.QueryRowContext(ctx, "PRAGMA database_list").Scan(&seq, &name, &path); err != nil {
				t.Fatal(err)
			}
			if path == "" {
				t.Fatal("missing SQLite file")
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			reader, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer reader.Close()
			if _, err := reader.db.ExecContext(ctx, "UPDATE token_registrations SET status='rejected', reason='revoked' WHERE token_id=? AND status='approved'", tokenID); err != nil {
				t.Fatal(err)
			}
			if err := activate(reader); err == nil {
				t.Fatal("revoked approval accepted after restart")
			}
			if _, err := reader.db.ExecContext(ctx, "UPDATE token_registrations SET status='approved', reason='verified_owner_onchain' WHERE token_id=? AND status='rejected'", tokenID); err != nil {
				t.Fatal(err)
			}
			if err := activate(reader); err != nil {
				t.Fatalf("restored approval replay: %v", err)
			}
			if _, err := reader.db.ExecContext(ctx, "UPDATE token_registrations SET owner_address=? WHERE token_id=? AND status='approved'", common.HexToAddress("0x3333333333333333333333333333333333333333").Hex(), tokenID); err != nil {
				t.Fatal(err)
			}
			if err := activate(reader); err == nil {
				t.Fatal("contradictory approval accepted after restart")
			}
			if _, err := reader.db.ExecContext(ctx, "UPDATE token_registrations SET owner_address=? WHERE token_id=? AND status='approved'", owner.Hex(), tokenID); err != nil {
				t.Fatal(err)
			}
			if err := activate(reader); err != nil {
				t.Fatalf("restored owner replay: %v", err)
			}
			action := kind + "_enable_authority_revalidated"
			var audits, receipts int
			if err := reader.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target=?", action, target).Scan(&audits); err != nil {
				t.Fatal(err)
			}
			if err := reader.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind=? AND request_key=?", kind, key).Scan(&receipts); err != nil {
				t.Fatal(err)
			}
			if audits != 1 || receipts != 1 {
				t.Fatalf("replay duplicated grant: audits=%d receipts=%d", audits, receipts)
			}
		})
	}
}
