package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaignScheduleWrites1034(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	expired := now.Add(-time.Minute)
	future := now.Add(time.Hour)
	base := domain.Campaign{ID: "schedule-1034", Name: "Schedule", TokenID: "native", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now, EndsAt: &expired}
	if _, err := s.CreateCampaign(ctx, base); err == nil {
		t.Fatal("created enabled expired campaign")
	}
	if _, err := s.CreateCampaignWithAudit(ctx, base, "admin"); err == nil {
		t.Fatal("created audited enabled expired campaign")
	}
	base.Enabled = false
	if _, err := s.CreateCampaign(ctx, base); err != nil {
		t.Fatal(err)
	}
	if err := s.SetCampaignEnabled(ctx, base.ID, true); err == nil {
		t.Fatal("enabled expired campaign")
	}
	base.Enabled = true
	if _, err := s.UpdateCampaign(ctx, base); err == nil {
		t.Fatal("updated expired campaign into enabled")
	}
	if _, err := s.UpdateCampaignWithAudit(ctx, base, "admin"); err == nil {
		t.Fatal("audited update enabled expired campaign")
	}
	base.Enabled = false
	base.StartsAt = &future
	if _, err := s.UpdateCampaign(ctx, base); err == nil {
		t.Fatal("accepted inverted schedule")
	}
	if _, err := s.UpdateCampaignWithAudit(ctx, base, "admin"); err == nil {
		t.Fatal("audited update accepted inverted schedule")
	}
	got, err := s.GetCampaign(ctx, base.ID)
	if err != nil || got.Enabled {
		t.Fatalf("invalid transition persisted: %+v %v", got, err)
	}
	base.StartsAt = nil
	base.EndsAt = &future
	base.Enabled = true
	if _, err := s.UpdateCampaign(ctx, base); err != nil {
		t.Fatalf("valid future window rejected: %v", err)
	}
}
