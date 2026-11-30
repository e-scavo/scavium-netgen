package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaign4635RollbackPreservesOrphanedInvitationReceipt(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	for _, id := range []string{"campaign4635_receipt", "campaign4635_clean"} {
		if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: id, Name: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
			t.Fatal(err)
		}
	}
	// Simulate a persisted replay result whose invitation row is missing.
	_, err := s.db.ExecContext(ctx, `INSERT INTO admin_invitation_request_results(actor,request_key,request_hash,result_json,created_at) VALUES(?,?,?,?,?)`, "operator", "key4635", "hash4635", `{"Code":"missing4635","CampaignID":"campaign4635_receipt"}`, formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCampaign(ctx, "campaign4635_receipt"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("receipt-backed campaign removed: %v", err)
	}
	if _, err := s.GetCampaign(ctx, "campaign4635_receipt"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCampaign(ctx, "campaign4635_clean"); err != nil {
		t.Fatalf("clean rollback: %v", err)
	}
}

func TestCampaign4636RollbackPreservesOrphanedInvitationAudit(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	id := "campaign4636_audit"
	if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: id, Name: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES(?,?,?,?,?)`, "invitation_create", "operator", "orphan_invitation4636", id, formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCampaign(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("audit-backed campaign removed: %v", err)
	}
	if _, err := s.GetCampaign(ctx, id); err != nil {
		t.Fatal(err)
	}
}
