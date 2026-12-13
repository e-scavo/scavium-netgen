package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaign4429SupersededReceiptHasTypedErrorAndNoSideEffects(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "receipt.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := domain.Campaign{ID: "campaign-4429", Name: "First", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err = s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err = s.UpdateCampaignKey4402(ctx, c, "operator", "first-4429"); err != nil {
		t.Fatal(err)
	}
	c.Name = "Second"
	if _, err = s.UpdateCampaignKey4402(ctx, c, "operator", "second-4429"); err != nil {
		t.Fatal(err)
	}
	c.Name = "First"
	if _, err = s.UpdateCampaignKey4402(ctx, c, "operator", "first-4429"); !errors.Is(err, ErrCampaignUpdateReplayStale4427) {
		t.Fatalf("want typed stale error, got %v", err)
	}
	persisted, err := s.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Name != "Second" {
		t.Fatalf("stale replay changed name: %q", persisted.Name)
	}
	logs, err := s.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, l := range logs {
		if l.Action == "campaign_update" && l.Target == c.ID {
			count++
		}
	}
	if count != 2 {
		t.Fatalf("unexpected audit count: %d", count)
	}
}
