package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaign4399DisableKeyReceiptAndConflict(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	for _, id := range []string{"campaign-4399-a", "campaign-4399-b"} {
		c := domain.Campaign{ID: id, Name: id, Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now}
		if _, err := s.CreateCampaign(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.DisableCampaignKey4399(ctx, "campaign-4399-a", "operator", "disable-4399"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableCampaignKey4399(ctx, "campaign-4399-a", "operator", "disable-4399"); err != nil {
		t.Fatalf("replay: %v", err)
	}
	if err := s.DisableCampaignKey4399(ctx, "campaign-4399-b", "operator", "disable-4399"); !errors.Is(err, ErrCampaignMutationKeyConflict4399) {
		t.Fatalf("cross-resource conflict: %v", err)
	}
	if err := s.DisableCampaignKey4399(ctx, "campaign-4399-a", "another", "disable-4399"); !errors.Is(err, ErrCampaignMutationKeyConflict4399) {
		t.Fatalf("cross-actor conflict: %v", err)
	}
	var receipts, audits int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_campaign_mutation_results WHERE operation='disable' AND request_key='disable-4399'`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_disable' AND target='campaign-4399-a'`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if receipts != 1 || audits != 1 {
		t.Fatalf("receipts=%d audits=%d", receipts, audits)
	}
}

func TestCampaign4400DisableCancelledDoesNotConsumeKey(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	c := domain.Campaign{ID: "campaign-4400", Name: "Cancel", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := s.DisableCampaignKey4399(cancelled, c.ID, "operator", "disable-4400"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	var receipts int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_campaign_mutation_results WHERE request_key='disable-4400'`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if receipts != 0 {
		t.Fatalf("cancelled request consumed key: %d", receipts)
	}
	if err := s.DisableCampaignKey4399(ctx, c.ID, "operator", "disable-4400"); err != nil {
		t.Fatal(err)
	}
}
