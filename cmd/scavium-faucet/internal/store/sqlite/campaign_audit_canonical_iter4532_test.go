package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestCampaign4532AuditedRejectsNoncanonicalIdentity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	c := domain.Campaign{ID: " audited4532 ", Name: "Original", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaignWithAudit(ctx, c, "operator"); err == nil {
		t.Fatal("audited create accepted noncanonical id")
	}
	var n int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE target='audited4532'").Scan(&n); err != nil || n != 0 {
		t.Fatalf("unexpected audit %d %v", n, err)
	}
	c.ID = "audited4532"
	if _, err := s.CreateCampaignWithAudit(ctx, c, "operator"); err != nil {
		t.Fatal(err)
	}
	c.ID = " audited4532 "
	c.Name = "Unwanted"
	if _, err := s.UpdateCampaignWithAudit(ctx, c, "operator"); err == nil {
		t.Fatal("audited update accepted noncanonical id")
	}
	got, err := s.GetCampaign(ctx, "audited4532")
	if err != nil || got.Name != "Original" {
		t.Fatalf("unexpected campaign %+v %v", got, err)
	}
}
