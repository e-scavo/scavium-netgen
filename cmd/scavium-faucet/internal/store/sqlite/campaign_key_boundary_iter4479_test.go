package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

func TestCampaign4479MutationKeysMatchAdminBoundary(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	campaign, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign4479", Name: "Original", Scope: domain.CampaignScopePublic}, "operator")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"", " bad", "bad ", "bad,alias", "bad\nline", strings.Repeat("a", 129), "é"} {
		if err := s.DisableCampaignKey4399(ctx, campaign.ID, "operator", key); err == nil {
			t.Fatalf("disable accepted %q", key)
		}
		changed := campaign
		changed.Name = "Changed"
		if _, err := s.UpdateCampaignKey4402(ctx, changed, "operator", key); err == nil {
			t.Fatalf("update accepted %q", key)
		}
	}
	current, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil || current.Name != "Original" {
		t.Fatalf("unexpected campaign: %+v %v", current, err)
	}
	var n int
	for _, q := range []string{"SELECT COUNT(*) FROM admin_campaign_mutation_results", "SELECT COUNT(*) FROM admin_audit_logs WHERE action IN ('campaign_disable','campaign_update')"} {
		if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 0 {
			t.Fatalf("unexpected effects: %s %d %v", q, n, err)
		}
	}
}
