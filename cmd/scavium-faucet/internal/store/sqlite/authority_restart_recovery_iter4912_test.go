package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// Iter4912-4913: a successful verified activation and its durable receipt must
// survive closing the writer connection. A second independently opened SQLite
// handle must replay the same key without a second grant/audit. After revocation,
// the same receipt must never become an authorization to enable the resource.
func TestAuthority4912VerifiedActivationRestartReplayAndRevocation(t *testing.T) {
	for _, kind := range []string{"token", "campaign"} {
		t.Run(kind, func(t *testing.T) {
			ctx := context.Background()
			writer := openTempStore(t)
			id, _, owner := setupActivationToken(t, writer)
			rpc := activationRPC{owner: owner, chainID: 31337}
			target := id
			if kind == "campaign" {
				if err := writer.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
					t.Fatal(err)
				}
				now := time.Now().UTC()
				target = "verified-restart-4912"
				if _, err := writer.CreateCampaign(ctx, domain.Campaign{ID: target, Name: "Restart", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
					t.Fatal(err)
				}
			}
			key := "verified-restart-4912-" + kind
			run := func(s *Store) error {
				if kind == "token" {
					return s.RevalidateAndEnableTokenKey4330(ctx, target, "operator", rpc, 31337, 2, common.Hash{}, key)
				}
				return s.RevalidateAndEnableCampaignKey4330(ctx, target, "operator", rpc, 31337, 2, common.Hash{}, key)
			}
			if err := run(writer); err != nil {
				t.Fatal(err)
			}
			var seq, name, file string
			if err := writer.db.QueryRowContext(ctx, "PRAGMA database_list").Scan(&seq, &name, &file); err != nil {
				t.Fatal(err)
			}
			if file == "" {
				t.Fatal("SQLite path unavailable")
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			reader, err := Open(file)
			if err != nil {
				t.Fatal(err)
			}
			defer reader.Close()
			if err := run(reader); err != nil {
				t.Fatalf("replay after reopen: %v", err)
			}
			var count int
			if err := reader.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind=? AND request_key=?", kind, key).Scan(&count); err != nil || count != 1 {
				t.Fatalf("receipts=%d err=%v", count, err)
			}
			action := kind + "_enable_authority_revalidated"
			if err := reader.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target=?", action, target).Scan(&count); err != nil || count != 1 {
				t.Fatalf("audits=%d err=%v", count, err)
			}
			if kind == "token" {
				// Ordinary disable cannot revoke a verified grant. Use
				// independent, signed extraordinary revocation instead.
				now := time.Now().UTC()
				dependent := "verified-restart-4912-dependent"
				if _, err := reader.CreateCampaign(ctx, domain.Campaign{ID: dependent, Name: "Dependent", TokenID: target, Scope: domain.CampaignScopePublic, Enabled: false, CreatedAt: now, UpdatedAt: now}); err != nil {
					t.Fatal(err)
				}
				if err := reader.RevalidateAndEnableCampaign(ctx, dependent, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
					t.Fatal(err)
				}
				revokeVerifiedCampaign5814(t, reader, target, dependent)
			} else {
				err = reader.DisableCampaignWithAudit(ctx, target, "operator")
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := run(reader); !errors.Is(err, ErrVerifiedActivationReplayStale4438) {
				t.Fatalf("revoked replay: %v", err)
			}
			if err := reader.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target=?", action, target).Scan(&count); err != nil || count != 1 {
				t.Fatalf("revoked replay added grant audit: %d %v", count, err)
			}
		})
	}
}
