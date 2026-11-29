package sqlite

import (
	"context"
	"errors"
	"testing"
)

// A later verified activation invalidates the effect of an old disable receipt.
// This test simulates the committed activation state; actual RPC verification is
// independently exercised by the authority activation tests.
func TestCampaign4432DisableReceiptCannotUndoLaterActivation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := campaignEdge4420(t, s, "campaign-4432")
	if err := s.DisableCampaignKey4399(ctx, c.ID, "operator", "disable-4432"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=1 WHERE id=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableCampaignKey4399(ctx, c.ID, "operator", "disable-4432"); !errors.Is(err, ErrCampaignDisableReplayStale4431) {
		t.Fatalf("stale replay: %v", err)
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("activation overwritten: %+v %v", got, err)
	}
	mutationCounts4420(t, s, "disable", "disable-4432", 1)
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_disable' AND target=?`, c.ID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("disable audit count=%d err=%v", n, err)
	}
	if err := s.DisableCampaignKey4399(ctx, c.ID, "different-actor", "disable-4432"); !errors.Is(err, ErrCampaignMutationKeyConflict4399) {
		t.Fatalf("actor conflict after activation: %v", err)
	}
}
