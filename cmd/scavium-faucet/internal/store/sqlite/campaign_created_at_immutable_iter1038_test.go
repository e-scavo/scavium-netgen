package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestCampaign1038DirectUpdateCannotRewriteCreationHistory(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	c := domain.Campaign{ID: "immutable-1038", Name: "Original", Scope: domain.CampaignScopePublic, CreatedAt: created, UpdatedAt: created}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	c.CreatedAt = created.Add(-24 * time.Hour)
	c.Name = "Updated"
	updated, err := s.UpdateCampaign(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.CreatedAt.Equal(created) {
		t.Fatalf("creation history changed: %v want %v", updated.CreatedAt, created)
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Updated" || !got.CreatedAt.Equal(created) {
		t.Fatalf("unexpected persisted campaign: %+v", got)
	}
}
