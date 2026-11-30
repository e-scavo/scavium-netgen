package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter4939: unlike an ABORT trigger (which fails an INSERT), a deferred FK
// constraint is evaluated at COMMIT. It verifies that a late SQLite commit
// rejection rolls back the grant, its audit and its durable receipt together.
func TestAuthority4939VerifiedActivationDeferredCommitRollback(t *testing.T) {
	for _, poolSize := range []int{1, 4} {
		t.Run(fmt.Sprintf("pool-%d", poolSize), func(t *testing.T) {
			testAuthorityDeferredCommit4944(t, poolSize)
		})
	}
}

func testAuthorityDeferredCommit4944(t *testing.T, poolSize int) {
	for _, kind := range []string{"token", "campaign"} {
		for _, keyed := range []bool{false, true} {
			mode := "unkeyed"
			if keyed {
				mode = "keyed"
			}
			t.Run(kind+"/"+mode, func(t *testing.T) {
				ctx := context.Background()
				s := openTempStore(t)
				defer s.Close()
				s.db.SetMaxOpenConns(poolSize)
				// Iter4944: foreign_keys is connection-local. Enable it on every
				// pooled connection, including the writer selected for COMMIT.
				pinned := make([]*sql.Conn, 0, poolSize)
				for i := 0; i < poolSize; i++ {
					conn, err := s.db.Conn(ctx)
					if err != nil {
						t.Fatal(err)
					}
					pinned = append(pinned, conn)
					if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys=ON"); err != nil {
						t.Fatal(err)
					}
				}
				for _, conn := range pinned {
					if err := conn.Close(); err != nil {
						t.Fatal(err)
					}
				}
				var enabled int
				if err := s.db.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&enabled); err != nil || enabled != 1 {
					t.Fatalf("FK enforcement disabled: %d %v", enabled, err)
				}
				id, _, owner := setupActivationToken(t, s)
				rpc := activationRPC{owner: owner, chainID: 31337}
				target, key := id, "commit-4939-token"
				if kind == "campaign" {
					if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
						t.Fatal(err)
					}
					target, key = "commit-4939-campaign", "commit-4939-campaign-key"
					now := time.Now().UTC()
					if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: target, Name: "Commit", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
						t.Fatal(err)
					}
				}
				run := func() error {
					if kind == "token" {
						if keyed {
							return s.RevalidateAndEnableTokenKey4330(ctx, target, "operator", rpc, 31337, 2, common.Hash{}, key)
						}
						return s.RevalidateAndEnableToken(ctx, target, "operator", rpc, 31337, 2, common.Hash{})
					}
					if keyed {
						return s.RevalidateAndEnableCampaignKey4330(ctx, target, "operator", rpc, 31337, 2, common.Hash{}, key)
					}
					return s.RevalidateAndEnableCampaign(ctx, target, "operator", rpc, 31337, 2, common.Hash{})
				}
				triggerTable := "admin_verified_activation_results"
				if !keyed {
					triggerTable = "admin_audit_logs"
				}
				statements := []string{
					"CREATE TABLE commit4939_parent(id INTEGER PRIMARY KEY)",
					"CREATE TABLE commit4939_child(id INTEGER REFERENCES commit4939_parent(id) DEFERRABLE INITIALLY DEFERRED)",
					"CREATE TRIGGER commit4939_fault AFTER INSERT ON " + triggerTable + " BEGIN INSERT INTO commit4939_child(id) VALUES(999); END",
				}
				for _, stmt := range statements {
					if _, err := s.db.ExecContext(ctx, stmt); err != nil {
						t.Fatal(err)
					}
				}
				if err := run(); err == nil {
					t.Fatal("deferred FK commit failure was accepted")
				}
				// Iter4941: the production path must roll back without caller cleanup.
				var active bool
				table := "faucet_tokens"
				if kind == "campaign" {
					table = "campaigns"
				}
				if err := s.db.QueryRowContext(ctx, "SELECT enabled FROM "+table+" WHERE id=?", target).Scan(&active); err != nil || active {
					t.Fatalf("grant survived rejected commit: enabled=%v err=%v", active, err)
				}
				var audits, receipts int
				action := kind + "_enable_authority_revalidated"
				if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target=?", action, target).Scan(&audits); err != nil {
					t.Fatal(err)
				}
				if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind=? AND request_key=?", kind, key).Scan(&receipts); err != nil {
					t.Fatal(err)
				}
				if audits != 0 || receipts != 0 {
					t.Fatalf("partial commit: audits=%d receipts=%d", audits, receipts)
				}
				if _, err := s.db.ExecContext(ctx, "DROP TRIGGER commit4939_fault"); err != nil {
					t.Fatal(err)
				}
				if err := run(); err != nil {
					t.Fatalf("retry after commit failure: %v", err)
				}
				if keyed {
					if err := run(); err != nil {
						t.Fatalf("idempotent replay: %v", err)
					}
				}
				if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target=?", action, target).Scan(&audits); err != nil {
					t.Fatal(err)
				}
				if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind=? AND request_key=?", kind, key).Scan(&receipts); err != nil {
					t.Fatal(err)
				}
				expectedReceipts := 0
				if keyed {
					expectedReceipts = 1
				}
				if audits != 1 || receipts != expectedReceipts {
					t.Fatalf("recovery counts: audits=%d receipts=%d", audits, receipts)
				}
			})
		}
	}
}
