package sqlite

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func campaignEdge4420(t *testing.T, s *Store, id string) domain.Campaign {
	t.Helper()
	now := time.Now().UTC()
	c, err := s.CreateCampaign(context.Background(), domain.Campaign{ID: id, Name: "Before", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func mutationCounts4420(t *testing.T, s *Store, op, key string, want int) {
	t.Helper()
	var n int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM admin_campaign_mutation_results WHERE operation=? AND request_key=?`, op, key).Scan(&n); err != nil || n != want {
		t.Fatalf("%s receipt %s count=%d err=%v", op, key, n, err)
	}
}

// A rejected mutation must not reserve its key or emit an audit entry.
func TestCampaign4420RejectedDisableDoesNotReserveKey(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.DisableCampaignKey4399(ctx, "missing-4420", "operator", "key-4420"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing campaign: %v", err)
	}
	mutationCounts4420(t, s, "disable", "key-4420", 0)
	c := campaignEdge4420(t, s, "missing-4420")
	if err := s.DisableCampaignKey4399(ctx, c.ID, "operator", "key-4420"); err != nil {
		t.Fatalf("retry after create: %v", err)
	}
	mutationCounts4420(t, s, "disable", "key-4420", 1)
	if err := s.DisableCampaignKey4399(ctx, c.ID, "operator", "key-4420"); err != nil {
		t.Fatalf("replay: %v", err)
	}
	if err := s.DisableCampaignKey4399(ctx, c.ID, "another", "key-4420"); !errors.Is(err, ErrCampaignMutationKeyConflict4399) {
		t.Fatalf("actor conflict: %v", err)
	}
}

func TestCampaign4421DisableKeyCannotMoveBetweenCampaigns(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	a := campaignEdge4420(t, s, "a-4421")
	b := campaignEdge4420(t, s, "b-4421")
	if err := s.DisableCampaignKey4399(ctx, a.ID, "operator", "key-4421"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableCampaignKey4399(ctx, b.ID, "operator", "key-4421"); !errors.Is(err, ErrCampaignMutationKeyConflict4399) {
		t.Fatalf("cross-campaign key reuse: %v", err)
	}
	got, err := s.GetCampaign(ctx, b.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("second campaign modified: %+v %v", got, err)
	}
	mutationCounts4420(t, s, "disable", "key-4421", 1)
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_disable' AND target=?`, b.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("second campaign audit=%d err=%v", n, err)
	}
}

func TestCampaign4422InvalidMutationKeysLeaveNoSideEffects(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := campaignEdge4420(t, s, "campaign-4422")
	for _, key := range []string{"", " leading", "trailing ", "line\nbreak", strings.Repeat("x", 201)} {
		c.Name = "Invalid"
		if _, err := s.UpdateCampaignKey4402(ctx, c, "operator", key); err == nil {
			t.Fatalf("update accepted invalid key %q", key)
		}
		if err := s.DisableCampaignKey4399(ctx, c.ID, "operator", key); err == nil {
			t.Fatalf("disable accepted invalid key %q", key)
		}
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || !got.Enabled || got.Name != "Before" {
		t.Fatalf("invalid keys changed campaign: %+v %v", got, err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_campaign_mutation_results WHERE campaign_id=?`, c.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("invalid keys receipts=%d err=%v", n, err)
	}
}

// A previously successful update cannot overwrite a newer update on replay.
func TestCampaign4423StaleUpdateReplayCannotOverwriteNewerUpdate(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := campaignEdge4420(t, s, "campaign-4423")
	c.Name = "First"
	if _, err := s.UpdateCampaignKey4402(ctx, c, "operator", "key-first-4423"); err != nil {
		t.Fatal(err)
	}
	c.Name = "Second"
	if _, err := s.UpdateCampaignKey4402(ctx, c, "operator", "key-second-4423"); err != nil {
		t.Fatal(err)
	}
	c.Name = "First"
	if _, err := s.UpdateCampaignKey4402(ctx, c, "operator", "key-first-4423"); err == nil {
		t.Fatal("stale replay accepted")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || got.Name != "Second" {
		t.Fatalf("newer update overwritten: %+v %v", got, err)
	}
	mutationCounts4420(t, s, "update", "key-first-4423", 1)
	mutationCounts4420(t, s, "update", "key-second-4423", 1)
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_update' AND target=?`, c.ID).Scan(&n); err != nil || n != 2 {
		t.Fatalf("update audits=%d err=%v", n, err)
	}
}
