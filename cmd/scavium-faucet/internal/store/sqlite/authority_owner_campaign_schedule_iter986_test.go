package sqlite

import (
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The final validation must use the time at the write boundary, not a
// timestamp captured before waiting for a SQLite writer or audit insert.
func TestOwnerCampaign986ScheduleRecheckedAtCommitBoundary(t *testing.T) {
	now := time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC)
	start := now.Add(-time.Hour)
	end := now.Add(time.Second)
	campaign := domain.Campaign{Enabled: true, StartsAt: &start, EndsAt: &end}
	if err := validateOwnerCampaignSchedule985(campaign, now); err != nil {
		t.Fatalf("valid at preflight: %v", err)
	}
	if err := validateOwnerCampaignSchedule985(campaign, end); err == nil {
		t.Fatal("expired at commit boundary must be rejected")
	}
	campaign.Enabled = false
	if err := validateOwnerCampaignSchedule985(campaign, end.Add(time.Hour)); err != nil {
		t.Fatalf("historical disabled campaign should remain editable: %v", err)
	}
}
