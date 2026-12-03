package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaign5925DisableKeyReplayRequiresOriginalAudit(t *testing.T) {
	for _, drift := range []string{"deleted", "actor", "duplicate", "detail"} {
		t.Run(drift, func(t *testing.T) {
			ctx := context.Background()
			s := openTempStore(t)
			defer s.Close()
			c := domain.Campaign{ID: "campaign5925", Name: "Old", Enabled: true, Scope: domain.CampaignScopePublic}
			if _, err := s.CreateCampaign(ctx, c); err != nil {
				t.Fatal(err)
			}
			call := func() error { return s.DisableCampaignKey4399(ctx, c.ID, "operator", "disable5925") }
			if err := call(); err != nil {
				t.Fatal(err)
			}
			if err := call(); err != nil {
				t.Fatalf("valid replay: %v", err)
			}
			q := ""
			switch drift {
			case "deleted":
				q = "DELETE FROM admin_audit_logs WHERE action='campaign_disable' AND target='campaign5925'"
			case "actor":
				q = "UPDATE admin_audit_logs SET actor='forged' WHERE action='campaign_disable' AND target='campaign5925'"
			case "duplicate":
				q = "INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) SELECT action,actor,target,detail,created_at FROM admin_audit_logs WHERE action='campaign_disable' AND target='campaign5925'"
			case "detail":
				q = "UPDATE admin_audit_logs SET detail='altered' WHERE action='campaign_disable' AND target='campaign5925'"
			}
			if _, err := s.db.ExecContext(ctx, q); err != nil {
				t.Fatal(err)
			}
			if err := call(); !errors.Is(err, ErrCampaignDisableReplayStale4431) {
				t.Fatalf("%s replay with altered audit accepted: %v", drift, err)
			}
		})
	}
}
