package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaign4531DirectRejectsNoncanonicalIdentity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	c := domain.Campaign{ID: " campaign4531 ", Name: "Original", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, c); err == nil {
		t.Fatal("create accepted noncanonical id")
	}
	var n int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM campaigns WHERE id='campaign4531'").Scan(&n); err != nil || n != 0 {
		t.Fatalf("unexpected create side effect %d: %v", n, err)
	}
	c.ID = "campaign4531"
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	c.ID = " campaign4531 "
	c.Name = "Unwanted"
	if _, err := s.UpdateCampaign(ctx, c); err == nil {
		t.Fatal("update accepted noncanonical id")
	}
	got, err := s.GetCampaign(ctx, "campaign4531")
	if err != nil || got.Name != "Original" {
		t.Fatalf("unexpected persisted campaign %+v %v", got, err)
	}
	c.ID = "campaign4531"
	c.Name = "Updated"
	if _, err := s.UpdateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
}
