package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaign4547RejectsNoncanonicalTokenReference(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	c := domain.Campaign{ID: "campaign4547", Name: "Original", TokenID: " token4547 ", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, c); err == nil {
		t.Fatal("direct create accepted token alias")
	}
	if _, err := s.CreateCampaignWithAudit(ctx, c, "operator"); err == nil {
		t.Fatal("audited create accepted token alias")
	}
	var n int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM campaigns WHERE id=?", c.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("create side effect %d: %v", n, err)
	}
	c.TokenID = ""
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	c.TokenID = " token4547 "
	if _, err := s.UpdateCampaign(ctx, c); err == nil {
		t.Fatal("direct update accepted token alias")
	}
	if _, err := s.UpdateCampaignWithAudit(ctx, c, "operator"); err == nil {
		t.Fatal("audited update accepted token alias")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || got.TokenID != "" {
		t.Fatalf("update side effect %+v: %v", got, err)
	}
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE target=?", c.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("audit side effect %d: %v", n, err)
	}
}
