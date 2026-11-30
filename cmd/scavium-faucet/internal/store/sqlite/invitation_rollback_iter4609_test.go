package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Audited creations must not be erased by the compensating, unaudited rollback API.
func TestInvitation4609RollbackPreservesAuditedCreation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign-4609", Name: "Test", Scope: domain.CampaignScopePublic, Enabled: true}, "operator"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateInvitationCodeWithAudit(ctx, domain.InvitationCode{Code: "invite-4609", CampaignID: "campaign-4609", Enabled: true}, "operator"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteInvitationCode(ctx, "invite-4609"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("audited invitation deleted: %v", err)
	}
	if _, err := s.GetInvitationCode(ctx, "invite-4609"); err != nil {
		t.Fatalf("audited invitation missing: %v", err)
	}
}

func TestInvitation4610RollbackPreservesKeyedReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign-4610", Name: "Test", Scope: domain.CampaignScopePublic, Enabled: true}, "operator"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateInvitationCodeWithAuditKey(ctx, domain.InvitationCode{Code: "invite-4610", CampaignID: "campaign-4610", Enabled: true}, "operator", "key-4610"); err != nil {
		t.Fatal(err)
	}
	// Even if audit history was externally damaged, the replay record protects the creation.
	if _, err := s.db.Exec(`DELETE FROM admin_audit_logs WHERE action='invitation_create' AND target='invite-4610'`); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteInvitationCode(ctx, "invite-4610"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("keyed invitation deleted: %v", err)
	}
	if _, err := s.GetInvitationCode(ctx, "invite-4610"); err != nil {
		t.Fatalf("keyed invitation missing: %v", err)
	}
}
