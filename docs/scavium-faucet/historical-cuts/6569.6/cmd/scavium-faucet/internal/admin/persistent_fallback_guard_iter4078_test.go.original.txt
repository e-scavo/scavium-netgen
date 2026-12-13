package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// SQLite audit persistence without the optional mutation interfaces must not
// silently redirect writes to an unrelated in-memory admin service.
type auditOnlyReadIter4078 struct {
	ReadStore
	AuditStore
}

func TestAdmin4078NoPersistentMutationFallback(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "guard.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	svc := NewSQLiteReadAdminService(auditOnlyReadIter4078{ReadStore: db, AuditStore: db})
	checks := []struct {
		name string
		run  func() error
	}{
		{"blocklist-add", func() error {
			return svc.BlocklistAdd(ctx, abuse.KeyType("wallet"), "0x1111111111111111111111111111111111111111", "reason", "operator")
		}},
		{"blocklist-remove", func() error {
			return svc.BlocklistRemove(ctx, abuse.KeyType("wallet"), "0x1111111111111111111111111111111111111111", "operator")
		}},
		{"policy-set", func() error {
			_, err := svc.SetRuntimePolicy(ctx, SetRuntimePolicyRequest{CooldownSeconds: 10}, "operator")
			return err
		}},
		{"policy-clear", func() error { return svc.ClearRuntimePolicy(ctx, "operator") }},
		{"campaign-create", func() error {
			_, err := svc.CreateCampaign(ctx, CampaignRequest{ID: "guard", Name: "Guard", Scope: string(domain.CampaignScopePublic)}, "operator")
			return err
		}},
		{"campaign-update", func() error {
			_, err := svc.UpdateCampaign(ctx, "guard", CampaignRequest{ID: "guard"}, "operator")
			return err
		}},
		{"campaign-disable", func() error { return svc.DisableCampaign(ctx, "guard", "operator") }},
		{"invitation-create", func() error {
			_, err := svc.CreateInvitationCode(ctx, InvitationCodeRequest{Code: "GUARD", CampaignID: "guard"}, "operator")
			return err
		}},
		{"allowlist-add", func() error {
			return svc.AddAllowlistEntry(ctx, AllowlistAddRequest{CampaignID: "guard", Address: "0x1111111111111111111111111111111111111111"}, "operator")
		}},
		{"token-create", func() error { _, err := svc.CreateToken(ctx, TokenRequest{}, "operator"); return err }},
		{"token-update", func() error { _, err := svc.UpdateToken(ctx, "guard", TokenRequest{}, "operator"); return err }},
		{"token-disable", func() error { return svc.DisableToken(ctx, "guard", "operator") }},
		{"registration-review", func() error {
			_, err := svc.ReviewTokenRegistration(ctx, "guard", RegistrationReviewRequest{Status: "approved"}, "operator")
			return err
		}},
	}
	for _, tc := range checks {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.run(); !errors.Is(err, ErrAtomicAuditRequired) {
				t.Fatalf("want fail-closed, got %v", err)
			}
		})
	}
	audits, err := db.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 0 {
		t.Fatalf("unexpected durable audits: %d", len(audits))
	}
	if _, err := db.GetCampaign(ctx, "guard"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unexpected campaign: %v", err)
	}
}
