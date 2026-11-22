package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestCampaignRollback1825ExpiredOffsetFailsClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	zone := time.FixedZone("plus-nine", 9*3600)
	start := now.Add(-2 * time.Hour).In(zone)
	end := now.Add(-time.Nanosecond).In(zone)
	c := domain.Campaign{ID: "rollback1825", Name: "expired", TokenID: "native", Scope: domain.CampaignScopePublic, StartsAt: &start, EndsAt: &end}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	if err := s.SetCampaignEnabled(ctx, c.ID, true); err == nil {
		t.Fatal("expired campaign activated")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || got.Enabled {
		t.Fatalf("expired campaign state changed: %+v %v", got, err)
	}
	if err := s.SetCampaignEnabled(ctx, c.ID, false); err != nil {
		t.Fatalf("disable expired campaign: %v", err)
	}
}
