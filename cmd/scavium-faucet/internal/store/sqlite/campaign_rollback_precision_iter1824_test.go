package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestCampaignRollback1824NanosecondScheduleAndOffsets(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	start := now.Add(time.Hour).In(time.FixedZone("minus-five", -5*3600))
	end := start.Add(time.Nanosecond)
	c := domain.Campaign{ID: "rollback1824", Name: "rollback", TokenID: "native", Scope: domain.CampaignScopePublic, StartsAt: &start, EndsAt: &end}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	if err := s.SetCampaignEnabled(ctx, c.ID, true); err != nil {
		t.Fatalf("valid nanosecond schedule rejected: %v", err)
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("not enabled: %+v %v", got, err)
	}
	if err := s.SetCampaignEnabled(ctx, c.ID, false); err != nil {
		t.Fatal(err)
	}
	// A malformed/inverted schedule must never be activated, even if it came
	// from a legacy row or an external administrative migration.
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET starts_at=?, ends_at=? WHERE id=?`, formatTime(end.Add(time.Nanosecond)), formatTime(end), c.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.SetCampaignEnabled(ctx, c.ID, true); err == nil {
		t.Fatal("accepted inverted stored schedule")
	}
	got, err = s.GetCampaign(ctx, c.ID)
	if err != nil || got.Enabled {
		t.Fatalf("invalid schedule enabled: %+v %v", got, err)
	}
}
