package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAdmin5924KeyedAuditsSurviveSQLiteReopenAndRepair(t *testing.T) {
	for _, kind := range []string{"claim_retry", "claim_cancel", "invitation", "token"} {
		t.Run(kind, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "receipt.db")
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.Migrate(ctx); err != nil {
				t.Fatal(err)
			}
			var replay func(*Store) error
			var action, target string
			switch kind {
			case "claim_retry", "claim_cancel":
				cl := testClaim("claim5924")
				retry := kind == "claim_retry"
				cl.Status = domain.ClaimStatusQueued
				action = "cancel_claim"
				if retry {
					cl.Status = domain.ClaimStatusFailed
					action = "retry_claim"
				}
				target = cl.ID
				if _, err := s.CreateClaim(ctx, cl); err != nil {
					t.Fatal(err)
				}
				replay = func(db *Store) error {
					return db.AdminClaimControlWithAuditKey(ctx, retry, cl.ID, "operator", "key5924")
				}
			case "invitation":
				if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign5924", Name: "New", Scope: domain.CampaignScopePublic, Enabled: true}, "operator"); err != nil {
					t.Fatal(err)
				}
				inv := domain.InvitationCode{Code: "invite5924", CampaignID: "campaign5924", MaxUses: 2, Enabled: true}
				action, target = "invitation_create", inv.Code
				replay = func(db *Store) error {
					_, err := db.CreateInvitationCodeWithAuditKey(ctx, inv, "operator", "key5924")
					return err
				}
			case "token":
				token := domain.FaucetTokenCatalogEntry{ID: "token5924", Symbol: "TST", Name: "New", Type: domain.TokenTypeNative, Enabled: true, Source: "admin", AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(0)}
				action, target = "token_create", token.ID
				replay = func(db *Store) error {
					_, err := db.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "key5924")
					return err
				}
			}
			if err := replay(s); err != nil {
				t.Fatal(err)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if err := replay(s); err != nil {
				t.Fatalf("valid replay after reopen: %v", err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET actor='forged' WHERE action=? AND target=?`, action, target); err != nil {
				t.Fatal(err)
			}
			got := replay(s)
			if kind == "invitation" && !errors.Is(got, ErrAdminInvitationReplayStateConflict) || kind == "token" && !errors.Is(got, ErrAdminTokenReplayStateConflict) || (kind == "claim_retry" || kind == "claim_cancel") && !errors.Is(got, ErrClaimControlReplayStateConflict) {
				t.Fatalf("forged audit replay accepted: %v", got)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET actor='operator' WHERE action=? AND target=?`, action, target); err != nil {
				t.Fatal(err)
			}
			if err := replay(s); err != nil {
				t.Fatalf("repaired receipt replay: %v", err)
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target=?`, action, target).Scan(&n); err != nil || n != 1 {
				t.Fatalf("audit count after replay %d: %v", n, err)
			}
		})
	}
}
