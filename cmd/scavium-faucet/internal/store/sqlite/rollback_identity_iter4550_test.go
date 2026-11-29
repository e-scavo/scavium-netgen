package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestRollback4550RejectsNoncanonicalIdentityWithoutSideEffects(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	c := domain.Campaign{ID: "rollback4550", Name: "Campaign", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	for name, run := range map[string]func() error{
		"disable": func() error { return s.DisableCampaign(ctx, " rollback4550 ") },
		"enable":  func() error { return s.SetCampaignEnabled(ctx, " rollback4550 ", true) },
		"delete":  func() error { return s.DeleteCampaign(ctx, " rollback4550 ") },
	} {
		if err := run(); err == nil {
			t.Fatalf("%s accepted alias", name)
		}
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || got.Enabled {
		t.Fatalf("unexpected campaign state: %+v %v", got, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM campaigns WHERE id=?", c.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("campaign changed: %d %v", count, err)
	}
	for name, run := range map[string]func() error{
		"token-enable":  func() error { return s.SetFaucetTokenEnabled(ctx, " token4550 ", true) },
		"token-disable": func() error { return s.SetFaucetTokenEnabled(ctx, " token4550 ", false) },
		"token-delete":  func() error { return s.DeleteFaucetToken(ctx, " token4550 ") },
	} {
		if err := run(); err == nil {
			t.Fatalf("%s accepted alias", name)
		}
	}
}

func TestRollback4551CanonicalCampaignLifecycleStillWorks(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	c := domain.Campaign{ID: "rollback4551", Name: "Campaign", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	if err := s.SetCampaignEnabled(ctx, c.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableCampaign(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCampaign(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetCampaign(ctx, c.ID); err == nil {
		t.Fatal("campaign still exists")
	}
}
