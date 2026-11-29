package sqlite

import (
	"context"
	"testing"
	"time"
)

func TestCampaign4493DisableVersionMonotonicFuture(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := campaignEdge4420(t, s, "campaign4493")
	future := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET updated_at=? WHERE id=?`, formatTime(future), c.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableCampaignKey4399(ctx, c.ID, "operator", "key4493"); err != nil {
		t.Fatal(err)
	}
	var stamp string
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id=?`, c.ID).Scan(&stamp); err != nil {
		t.Fatal(err)
	}
	got, err := parseTime(stamp)
	if err != nil || !got.After(future) {
		t.Fatalf("version=%q err=%v", stamp, err)
	}
	if err := s.DisableCampaignKey4399(ctx, c.ID, "operator", "key4493"); err != nil {
		t.Fatalf("replay: %v", err)
	}
}

func TestToken4494DisableVersionMonotonicFuture(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	seedToken4459(t, s, "token4494")
	future := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET updated_at=? WHERE id=?`, formatTime(future), "token4494"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token4494", "operator", "key4494"); err != nil {
		t.Fatal(err)
	}
	var stamp string
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM faucet_tokens WHERE id=?`, "token4494").Scan(&stamp); err != nil {
		t.Fatal(err)
	}
	got, err := parseTime(stamp)
	if err != nil || !got.After(future) {
		t.Fatalf("version=%q err=%v", stamp, err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token4494", "operator", "key4494"); err != nil {
		t.Fatalf("replay: %v", err)
	}
}
