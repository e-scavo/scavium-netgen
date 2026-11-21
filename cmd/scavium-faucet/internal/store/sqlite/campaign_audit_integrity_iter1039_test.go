package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaignAuditIntegrity1039(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	created := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	c := domain.Campaign{ID: "audit-integrity-1039", Name: "Original", Scope: domain.CampaignScopePublic, CreatedAt: created, UpdatedAt: created}
	if _, err := s.CreateCampaignWithAudit(ctx, c, "  "); err == nil {
		t.Fatal("created without audit actor")
	}
	if _, err := s.GetCampaign(ctx, c.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unaudited creation persisted: %v", err)
	}
	createdPersisted, err := s.CreateCampaignWithAudit(ctx, c, "admin")
	if err != nil {
		t.Fatal(err)
	}
	c.Name = "Changed"
	if _, err := s.UpdateCampaignWithAudit(ctx, c, "  "); err == nil {
		t.Fatal("updated without audit actor")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || got.Name != "Original" {
		t.Fatalf("unaudited update persisted: %+v %v", got, err)
	}
	c.CreatedAt = created.Add(-24 * time.Hour)
	updated, err := s.UpdateCampaignWithAudit(ctx, c, "admin")
	if err != nil {
		t.Fatal(err)
	}
	// Iter1408: creation metadata is server-owned since 1402; assert
	// immutability against the committed creation, not the forged input.
	if updated.Name != "Changed" || !updated.CreatedAt.Equal(createdPersisted.CreatedAt) {
		t.Fatalf("returned non-persisted metadata: %+v", updated)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM admin_audit_logs WHERE target = ?`, c.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("expected two committed audit entries, got %d", n)
	}
}
