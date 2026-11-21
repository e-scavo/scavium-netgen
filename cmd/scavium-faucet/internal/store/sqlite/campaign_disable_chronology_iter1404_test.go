package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaignDisable1404SharesMutationAndAuditTime(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	_, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "disable-1404", Name: "test", Scope: domain.CampaignScopePublic, Enabled: true}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DisableCampaignWithAudit(ctx, "disable-1404", "admin"); err != nil {
		t.Fatal(err)
	}
	var updated, audited string
	if err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM campaigns WHERE id=?`, "disable-1404").Scan(&updated); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT created_at FROM admin_audit_logs WHERE action='campaign_disable' AND target=?`, "disable-1404").Scan(&audited); err != nil {
		t.Fatal(err)
	}
	if updated != audited {
		t.Fatalf("mutation and audit chronology diverged: %q / %q", updated, audited)
	}
	if _, err := time.Parse(time.RFC3339Nano, updated); err != nil {
		t.Fatal(err)
	}
}
