package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Idempotency receipts are scoped by operation, and an older update receipt
// must not resurrect a campaign disabled by a later administrative mutation.
func TestCampaign4415UpdateThenDisableCannotReplayStaleUpdate(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	_, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign-4415", Name: "Original", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.GetCampaign(ctx, "campaign-4415")
	if err != nil {
		t.Fatal(err)
	}
	c.Name = "Updated"
	if _, err = s.UpdateCampaignKey4402(ctx, c, "operator", "shared-key-4415"); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableCampaignKey4399(ctx, c.ID, "operator", "shared-key-4415"); err != nil {
		t.Fatalf("same key across operations: %v", err)
	}
	if _, err = s.UpdateCampaignKey4402(ctx, c, "operator", "shared-key-4415"); err == nil {
		t.Fatal("stale update replay unexpectedly succeeded")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled || got.Name != "Updated" {
		t.Fatalf("stale replay changed state: %+v", got)
	}
	if err = s.DisableCampaignKey4399(ctx, c.ID, "operator", "shared-key-4415"); err != nil {
		t.Fatalf("disable replay: %v", err)
	}
	if err = s.DisableCampaignKey4399(ctx, c.ID, "other", "shared-key-4415"); !errors.Is(err, ErrCampaignMutationKeyConflict4399) {
		t.Fatalf("disable actor conflict: %v", err)
	}
	for _, op := range []string{"update", "disable"} {
		var n int
		if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_campaign_mutation_results WHERE operation=? AND request_key='shared-key-4415'", op).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("%s receipts=%d", op, n)
		}
		if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target='campaign-4415'", "campaign_"+op).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("%s audits=%d", op, n)
		}
	}
}
