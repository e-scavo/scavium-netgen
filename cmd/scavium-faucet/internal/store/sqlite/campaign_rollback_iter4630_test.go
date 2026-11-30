package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaign4630RollbackPreservesDependentInvitations(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	for _, id := range []string{"campaign4630_dependent", "campaign4630_clean"} {
		if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: id, Name: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.CreateInvitationCode(ctx, domain.InvitationCode{Code: "invite4630", CampaignID: "campaign4630_dependent", Enabled: true, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCampaign(ctx, "campaign4630_dependent"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("dependent campaign deleted: %v", err)
	}
	if _, err := s.GetCampaign(ctx, "campaign4630_dependent"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCampaign(ctx, "campaign4630_clean"); err != nil {
		t.Fatalf("clean rollback: %v", err)
	}
}

func TestCampaign4631RollbackPreservesDependentAllowlist(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	id := "campaign4631_allowlist"
	if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: id, Name: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO campaign_allowlist(campaign_id,address,note,created_at) VALUES (?,?,?,?)`, id, "0x0000000000000000000000000000000000000001", "", formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCampaign(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("allowlisted campaign deleted: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM campaign_allowlist WHERE campaign_id = ?`, id).Scan(&count); err != nil || count != 1 {
		t.Fatalf("allowlist count=%d err=%v", count, err)
	}
}
