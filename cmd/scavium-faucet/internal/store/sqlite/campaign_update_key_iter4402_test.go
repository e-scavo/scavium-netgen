package sqlite

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestCampaign4402UpdateReceiptReplayAndConflict(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	for _, id := range []string{"update-4402-a", "update-4402-b"} {
		_, err := s.CreateCampaign(ctx, domain.Campaign{ID: id, Name: "Before", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now})
		if err != nil {
			t.Fatal(err)
		}
	}
	c, err := s.GetCampaign(ctx, "update-4402-a")
	if err != nil {
		t.Fatal(err)
	}
	c.Name = "After"
	if _, err = s.UpdateCampaignKey4402(ctx, c, "operator", "update-4402"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.UpdateCampaignKey4402(ctx, c, "operator", "update-4402"); err != nil {
		t.Fatalf("replay: %v", err)
	}
	changed := c
	changed.Name = "Different"
	if _, err = s.UpdateCampaignKey4402(ctx, changed, "operator", "update-4402"); !errors.Is(err, ErrCampaignMutationKeyConflict4399) {
		t.Fatalf("payload conflict: %v", err)
	}
	changed = c
	changed.ID = "update-4402-b"
	if _, err = s.UpdateCampaignKey4402(ctx, changed, "operator", "update-4402"); !errors.Is(err, ErrCampaignMutationKeyConflict4399) {
		t.Fatalf("target conflict: %v", err)
	}
	if _, err = s.UpdateCampaignKey4402(ctx, c, "other", "update-4402"); !errors.Is(err, ErrCampaignMutationKeyConflict4399) {
		t.Fatalf("actor conflict: %v", err)
	}
	var receipts, audits int
	if err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_campaign_mutation_results WHERE operation='update' AND request_key='update-4402'").Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_update' AND target='update-4402-a'").Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if receipts != 1 || audits != 1 {
		t.Fatalf("receipts=%d audits=%d", receipts, audits)
	}
	changed = c
	changed.Name = "External"
	if _, err = s.UpdateCampaignWithAudit(ctx, changed, "operator"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.UpdateCampaignKey4402(ctx, c, "operator", "update-4402"); err == nil {
		t.Fatal("stale receipt must not replay changed state")
	}
}
func TestCampaign4403UpdateCancelledDoesNotConsumeKey(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	c := domain.Campaign{ID: "update-4403", Name: "Before", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	c.Name = "After"
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.UpdateCampaignKey4402(cancelled, c, "operator", "update-4403"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	var receipts int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_campaign_mutation_results WHERE request_key='update-4403'").Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if receipts != 0 {
		t.Fatal("cancelled request consumed key")
	}
	if _, err := s.UpdateCampaignKey4402(ctx, c, "operator", "update-4403"); err != nil {
		t.Fatal(err)
	}
}
