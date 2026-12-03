package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaign5973Pre073ReceiptsSurviveForwardOnlyUpgrade(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy5973.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"old-update5973", "old-disable5973"} {
		if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: id, Name: "before", Scope: domain.CampaignScopePublic, Enabled: true}); err != nil {
			t.Fatal(err)
		}
	}
	original, err := s.GetCampaign(ctx, "old-update5973")
	if err != nil {
		t.Fatal(err)
	}
	original.Name = "after"
	if _, err := s.UpdateCampaignKey4402(ctx, original, "operator", "old-update-key5973"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableCampaignKey4399(ctx, "old-disable5973", "operator", "old-disable-key5973"); err != nil {
		t.Fatal(err)
	}
	// The old database had neither digest column nor a migration marker.
	// Remove only the new schema extension to simulate the historical file.
	if _, err := s.db.ExecContext(ctx, `ALTER TABLE admin_campaign_mutation_results DROP COLUMN campaign_snapshot_sha256`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM schema_migrations WHERE name='073_admin_campaign_mutation_receipt_snapshot.sql'`); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	defer s.Close()
	for _, key := range []string{"old-update-key5973", "old-disable-key5973"} {
		var digest string
		if err := s.db.QueryRowContext(ctx, `SELECT campaign_snapshot_sha256 FROM admin_campaign_mutation_results WHERE request_key=?`, key).Scan(&digest); err != nil || digest != "" {
			t.Fatalf("old receipt %s rewritten: %q %v", key, digest, err)
		}
	}
	if _, err := s.UpdateCampaignKey4402(ctx, original, "operator", "old-update-key5973"); err != nil {
		t.Fatalf("legacy update replay: %v", err)
	}
	if err := s.DisableCampaignKey4399(ctx, "old-disable5973", "operator", "old-disable-key5973"); err != nil {
		t.Fatalf("legacy disable replay: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_campaign_mutation_results SET campaign_snapshot_sha256='forged' WHERE request_key='old-disable-key5973'`); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableCampaignKey4399(ctx, "old-disable5973", "operator", "old-disable-key5973"); !errors.Is(err, ErrCampaignDisableReplayStale4431) {
		t.Fatalf("forged digest accepted: %v", err)
	}
}

func TestCampaign5974NewReceiptSnapshotDurableAcrossReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "restart5974.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: "restart5974", Name: "before", Scope: domain.CampaignScopePublic, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableCampaignKey4399(ctx, "restart5974", "operator", "restart-key5974"); err != nil {
		t.Fatal(err)
	}
	var digest string
	if err := s.db.QueryRowContext(ctx, `SELECT campaign_snapshot_sha256 FROM admin_campaign_mutation_results WHERE request_key='restart-key5974'`).Scan(&digest); err != nil || len(digest) != 64 {
		t.Fatalf("invalid digest len=%d %v", len(digest), err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.DisableCampaignKey4399(ctx, "restart5974", "operator", "restart-key5974"); err != nil {
		t.Fatalf("reopen replay: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET name='forged' WHERE id='restart5974'`); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableCampaignKey4399(ctx, "restart5974", "operator", "restart-key5974"); !errors.Is(err, ErrCampaignDisableReplayStale4431) {
		t.Fatalf("reopen forged replay: %v", err)
	}
}
