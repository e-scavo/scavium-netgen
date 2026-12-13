package sqlite

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestCampaign3552CorruptScopeAndWindow(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "campaign.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC().Truncate(time.Second)
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	c := domain.Campaign{ID: "campaign-3552", Name: "Campaign", Scope: domain.CampaignScopePublic, StartsAt: &start, EndsAt: &end}
	if _, err = s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, query string
		value       any
	}{
		{"equal window", `UPDATE campaigns SET ends_at=? WHERE id='campaign-3552'`, formatTime(start)},
		{"inverted window", `UPDATE campaigns SET ends_at=? WHERE id='campaign-3552'`, formatTime(start.Add(-time.Second))},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.db.ExecContext(ctx, tc.query, tc.value); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=1 WHERE id=?`, c.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.GetCampaign(ctx, c.ID); err == nil {
				t.Fatal("corrupted campaign accepted")
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET scope=?,ends_at=?,enabled=0 WHERE id=?`, string(domain.CampaignScopePublic), formatTime(end), c.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.GetCampaign(ctx, c.ID); err != nil {
				t.Fatalf("restored campaign: %v", err)
			}
		})
	}
}
