package sqlite

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestInvitation5984CreateReplayRejectsForgedChronology(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "replay.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign5984", Name: "Campaign", Scope: domain.CampaignScopePublic, Enabled: true}, "operator"); err != nil {
		t.Fatal(err)
	}
	code := domain.InvitationCode{Code: "invite5984", CampaignID: "campaign5984", MaxUses: 2, Enabled: true}
	saved, err := s.CreateInvitationCodeWithAuditKey(ctx, code, "operator", "key5984")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateInvitationCodeWithAuditKey(ctx, code, "operator", "key5984"); err != nil {
		t.Fatalf("untampered replay: %v", err)
	}
	fake := saved.CreatedAt.Add(time.Minute)
	saved.CreatedAt, saved.UpdatedAt = fake, fake
	encoded, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE invitation_codes SET created_at=?,updated_at=? WHERE code=?`, formatTime(fake), formatTime(fake), code.Code); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_invitation_request_results SET result_json=? WHERE request_key=?`, string(encoded), "key5984"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateInvitationCodeWithAuditKey(ctx, code, "operator", "key5984"); !errors.Is(err, ErrAdminInvitationReplayStateConflict) {
		t.Fatalf("forged chronology passed invitation create replay: %v", err)
	}
}

func TestInvitation5988CreateReplayRejectsForgedUsageResult(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "usage5988.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign5988", Name: "Campaign", Scope: domain.CampaignScopePublic, Enabled: true}, "operator"); err != nil {
		t.Fatal(err)
	}
	code := domain.InvitationCode{Code: "invite5988", CampaignID: "campaign5988", MaxUses: 2, Enabled: true}
	saved, err := s.CreateInvitationCodeWithAuditKey(ctx, code, "operator", "key5988")
	if err != nil {
		t.Fatal(err)
	}
	saved.MaxUses = 9
	encoded, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE invitation_codes SET max_uses=? WHERE code=?`, saved.MaxUses, code.Code); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_invitation_request_results SET result_json=? WHERE request_key=?`, string(encoded), "key5988"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateInvitationCodeWithAuditKey(ctx, code, "operator", "key5988"); !errors.Is(err, ErrAdminInvitationReplayStateConflict) {
		t.Fatalf("forged invitation policy passed replay: %v", err)
	}
}
