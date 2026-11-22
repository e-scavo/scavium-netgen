package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A one-nanosecond campaign window must not be rounded away by a SQL
// julianday('now') predicate. All four administrative write paths share this
// contract; an inverted interval must still fail closed.
func TestCampaignAdmin1826OneNanosecondWindowAcrossWritePaths(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	start := time.Now().Add(24 * time.Hour).In(time.FixedZone("offset", -5*3600))
	end := start.Add(time.Nanosecond)
	c := domain.Campaign{ID: "admin-1826", Name: "nanosecond", Scope: domain.CampaignScopePublic, Enabled: true, StartsAt: &start, EndsAt: &end}
	created, err := s.CreateCampaign(ctx, c)
	if err != nil {
		t.Fatalf("CreateCampaign: %v", err)
	}
	c.CreatedAt = created.CreatedAt
	c.Name = "updated"
	if _, err = s.UpdateCampaign(ctx, c); err != nil {
		t.Fatalf("UpdateCampaign: %v", err)
	}
	c.ID = "audited-1826"
	c.CreatedAt = time.Time{}
	audited, err := s.CreateCampaignWithAudit(ctx, c, "admin")
	if err != nil {
		t.Fatalf("CreateCampaignWithAudit: %v", err)
	}
	c.CreatedAt = audited.CreatedAt
	c.Name = "audited-updated"
	if _, err = s.UpdateCampaignWithAudit(ctx, c, "admin"); err != nil {
		t.Fatalf("UpdateCampaignWithAudit: %v", err)
	}
	bad := end.Add(time.Nanosecond)
	c.StartsAt = &bad
	if _, err = s.UpdateCampaignWithAudit(ctx, c, "admin"); err == nil {
		t.Fatal("inverted schedule accepted")
	}
}
