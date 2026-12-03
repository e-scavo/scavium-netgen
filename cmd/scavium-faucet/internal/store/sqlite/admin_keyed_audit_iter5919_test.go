package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A durable replay must not report a successful administrative mutation when
// its original audit was removed, forged, or made ambiguous. Each case is
// constructed using the actual audited writer before corrupting the evidence.
func TestAdmin5919ClaimControlReplayRequiresAuditAndState(t *testing.T) {
	for _, retry := range []bool{false, true} {
		for _, drift := range []string{"deleted", "actor", "duplicate", "reason", "next_attempt"} {
			t.Run(map[bool]string{true: "retry", false: "cancel"}[retry]+"/"+drift, func(t *testing.T) {
				s := openTempStore(t)
				defer s.Close()
				ctx := context.Background()
				claim := testClaim("claim5919")
				claim.Status = domain.ClaimStatusQueued
				if retry {
					claim.Status = domain.ClaimStatusFailed
				}
				if _, err := s.CreateClaim(ctx, claim); err != nil {
					t.Fatal(err)
				}
				call := func() error { return s.AdminClaimControlWithAuditKey(ctx, retry, claim.ID, "operator", "key5919") }
				if err := call(); err != nil {
					t.Fatal(err)
				}
				if err := call(); err != nil {
					t.Fatalf("valid replay: %v", err)
				}
				action := "cancel_claim"
				if retry {
					action = "retry_claim"
				}
				var q string
				switch drift {
				case "deleted":
					q = "DELETE FROM admin_audit_logs WHERE action='" + action + "' AND target='claim5919'"
				case "actor":
					q = "UPDATE admin_audit_logs SET actor='other' WHERE action='" + action + "' AND target='claim5919'"
				case "duplicate":
					q = "INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) SELECT action,actor,target,detail,created_at FROM admin_audit_logs WHERE action='" + action + "' AND target='claim5919'"
				case "reason":
					q = "UPDATE requests SET reason='forged' WHERE id='claim5919'"
				case "next_attempt":
					q = "UPDATE requests SET next_attempt_at='2031-01-01T00:00:00Z' WHERE id='claim5919'"
				}
				if _, err := s.db.ExecContext(ctx, q); err != nil {
					t.Fatal(err)
				}
				if err := call(); !errors.Is(err, ErrClaimControlReplayStateConflict) {
					t.Fatalf("%s replay with changed evidence: got %v", drift, err)
				}
			})
		}
	}
}

func TestAdmin5920InvitationReplayRequiresOriginalAudit(t *testing.T) {
	for _, drift := range []string{"deleted", "actor", "duplicate", "detail"} {
		t.Run(drift, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign5920", Name: "Invite", Scope: domain.CampaignScopePublic, Enabled: true}, "operator"); err != nil {
				t.Fatal(err)
			}
			invite := domain.InvitationCode{Code: "invite5920", CampaignID: "campaign5920", MaxUses: 3, Enabled: true}
			replay := func() error {
				_, err := s.CreateInvitationCodeWithAuditKey(ctx, invite, "operator", "key5920")
				return err
			}
			if err := replay(); err != nil {
				t.Fatal(err)
			}
			if err := replay(); err != nil {
				t.Fatalf("valid replay: %v", err)
			}
			var q string
			switch drift {
			case "deleted":
				q = "DELETE FROM admin_audit_logs WHERE action='invitation_create' AND target='invite5920'"
			case "actor":
				q = "UPDATE admin_audit_logs SET actor='other' WHERE action='invitation_create' AND target='invite5920'"
			case "duplicate":
				q = "INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) SELECT action,actor,target,detail,created_at FROM admin_audit_logs WHERE action='invitation_create' AND target='invite5920'"
			case "detail":
				q = "UPDATE admin_audit_logs SET detail='other' WHERE action='invitation_create' AND target='invite5920'"
			}
			if _, err := s.db.ExecContext(ctx, q); err != nil {
				t.Fatal(err)
			}
			if err := replay(); !errors.Is(err, ErrAdminInvitationReplayStateConflict) {
				t.Fatalf("%s replay with changed evidence: got %v", drift, err)
			}
		})
	}
}

func TestAdmin5921TokenCreateReplayRequiresOriginalAudit(t *testing.T) {
	for _, drift := range []string{"deleted", "actor", "duplicate", "detail"} {
		t.Run(drift, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			token := domain.FaucetTokenCatalogEntry{ID: "token5921", Symbol: "TST", Name: "Catalog", Type: domain.TokenTypeNative, Enabled: true, Source: "admin", AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(0)}
			replay := func() error { _, err := s.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "key5921"); return err }
			if err := replay(); err != nil {
				t.Fatal(err)
			}
			if err := replay(); err != nil {
				t.Fatalf("valid replay: %v", err)
			}
			var q string
			switch drift {
			case "deleted":
				q = "DELETE FROM admin_audit_logs WHERE action='token_create' AND target='token5921'"
			case "actor":
				q = "UPDATE admin_audit_logs SET actor='other' WHERE action='token_create' AND target='token5921'"
			case "duplicate":
				q = "INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) SELECT action,actor,target,detail,created_at FROM admin_audit_logs WHERE action='token_create' AND target='token5921'"
			case "detail":
				q = "UPDATE admin_audit_logs SET detail='other' WHERE action='token_create' AND target='token5921'"
			}
			if _, err := s.db.ExecContext(ctx, q); err != nil {
				t.Fatal(err)
			}
			if err := replay(); !errors.Is(err, ErrAdminTokenReplayStateConflict) {
				t.Fatalf("%s replay with changed evidence: got %v", drift, err)
			}
		})
	}
}
