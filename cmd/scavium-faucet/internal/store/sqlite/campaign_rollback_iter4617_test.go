package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaign4617RollbackPreservesAnyAdministrativeAudit(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, action := range []string{"campaign_update", "campaign_allowlist_add", "campaign_disable"} {
		id := "campaign4617_" + action
		now := time.Now().UTC()
		if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: id, Name: "Rollback guard", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs(action, actor, target, detail, created_at) VALUES (?, ?, ?, ?, ?)`, action, "test", id, "", formatTime(now)); err != nil {
			t.Fatal(err)
		}
		if err := s.DeleteCampaign(ctx, id); !errors.Is(err, ErrNotFound) {
			t.Fatalf("%s: expected protected campaign, got %v", action, err)
		}
		if _, err := s.GetCampaign(ctx, id); err != nil {
			t.Fatalf("%s: campaign removed: %v", action, err)
		}
	}
}

func TestCampaign4618UnauditedRollbackStillWorks(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	id := "campaign4618"
	if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: id, Name: "Rollback", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCampaign(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetCampaign(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected removed campaign: %v", err)
	}
}
