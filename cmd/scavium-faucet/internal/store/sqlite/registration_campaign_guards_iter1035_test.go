package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestRegistrationReviewRequiresActorAndTimestamp1035(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, tc := range []struct {
		name, actor string
		at          time.Time
	}{
		{"blank actor", "   ", time.Now().UTC()},
		{"missing timestamp", "operator", time.Time{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.ReviewTokenRegistrationAtomic(ctx, "missing-registration", domain.TokenRegistrationRejected, "invalid", tc.actor, tc.at); err == nil {
				t.Fatal("accepted unauditable review")
			}
		})
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.ReviewTokenRegistrationAtomic(canceled, "missing-registration", domain.TokenRegistrationRejected, "invalid", "operator", time.Now().UTC()); err == nil {
		t.Fatal("accepted canceled review")
	}
}

func TestCampaignActivationSQLTimeGuard1035(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	end := now.Add(-time.Second)
	c := domain.Campaign{ID: "sql-time-1035", Name: "Time", TokenID: "native", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now, EndsAt: &end}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	c.Enabled = true
	if _, err := s.UpdateCampaign(ctx, c); err == nil {
		t.Fatal("enabled expired campaign via direct update")
	}
	if _, err := s.UpdateCampaignWithAudit(ctx, c, "operator"); err == nil {
		t.Fatal("enabled expired campaign via audited update")
	}
	if err := s.SetCampaignEnabled(ctx, c.ID, true); err == nil {
		t.Fatal("enabled expired campaign via flag update")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || got.Enabled {
		t.Fatalf("campaign activated: %+v, %v", got, err)
	}
}
