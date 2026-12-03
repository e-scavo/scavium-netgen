package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaign5971KeyedUpdateReplayRejectsLostAuditOrSilentStateDrift(t *testing.T) {
	for _, drift := range []struct{ name, mutation string }{
		{"audit_deleted", "DELETE FROM admin_audit_logs WHERE action='campaign_update' AND target='update5971'"},
		{"audit_actor", "UPDATE admin_audit_logs SET actor='forged' WHERE action='campaign_update' AND target='update5971'"},
		{"audit_duplicate", "INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) SELECT action,actor,target,detail,created_at FROM admin_audit_logs WHERE action='campaign_update' AND target='update5971'"},
		{"silent_created", "UPDATE campaigns SET created_at='2024-01-01T00:00:00Z' WHERE id='update5971'"},
	} {
		t.Run(drift.name, func(t *testing.T) {
			ctx := context.Background()
			s := openTempStore(t)
			defer s.Close()
			_, err := s.CreateCampaign(ctx, domain.Campaign{ID: "update5971", Name: "original", Scope: domain.CampaignScopePublic, Enabled: true})
			if err != nil {
				t.Fatal(err)
			}
			campaign, err := s.GetCampaign(ctx, "update5971")
			if err != nil {
				t.Fatal(err)
			}
			campaign.Name = "changed"
			replay := func() error { _, err := s.UpdateCampaignKey4402(ctx, campaign, "operator", "key5971"); return err }
			if err := replay(); err != nil {
				t.Fatal(err)
			}
			if err := replay(); err != nil {
				t.Fatalf("valid replay: %v", err)
			}
			if _, err := s.db.ExecContext(ctx, drift.mutation); err != nil {
				t.Fatal(err)
			}
			if err := replay(); !errors.Is(err, ErrCampaignUpdateReplayStale4427) {
				t.Fatalf("%s replay accepted: %v", drift.name, err)
			}
		})
	}
}
