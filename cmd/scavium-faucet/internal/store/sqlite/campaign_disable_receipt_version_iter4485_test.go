package sqlite

import (
	"context"
	"errors"
	"testing"
)

// A receipt certifies the exact disable transition, not any future disabled state.
func TestCampaign4485DisableReceiptRejectsSubsequentDisabledMutation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := campaignEdge4420(t, s, "campaign-4485")
	key := "disable-4485"
	if err := s.DisableCampaignKey4399(ctx, c.ID, "operator", key); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableCampaignKey4399(ctx, c.ID, "operator", key); err != nil {
		t.Fatalf("immediate replay: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at='2099-01-01T00:00:00Z' WHERE id=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableCampaignKey4399(ctx, c.ID, "operator", key); !errors.Is(err, ErrCampaignDisableReplayStale4431) {
		t.Fatalf("superseded receipt accepted: %v", err)
	}
	mutationCounts4420(t, s, "disable", key, 1)
}
