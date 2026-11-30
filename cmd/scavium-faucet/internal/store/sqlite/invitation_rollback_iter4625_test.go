package sqlite

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestInvitation4625RollbackPreservesOtherAuditActions(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign4625", Name: "Invitation audit", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateInvitationCode(ctx, domain.InvitationCode{Code: "inv4625", CampaignID: "campaign4625", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES('invitation_disable','admin','inv4625','',?)`, formatTime(now)); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteInvitationCode(ctx, "inv4625"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("audited invitation removed: %v", err)
	}
	if _, err := s.GetInvitationCode(ctx, "inv4625"); err != nil {
		t.Fatal(err)
	}
}
