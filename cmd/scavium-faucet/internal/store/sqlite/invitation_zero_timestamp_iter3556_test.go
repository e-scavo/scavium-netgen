package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestInvitation3556ZeroLifecycleTimestamps(t *testing.T) {
	for _, tc := range []struct{ name, query string }{
		{"zero-created", "UPDATE invitation_codes SET created_at='0001-01-01T00:00:00Z'"},
		{"zero-updated", "UPDATE invitation_codes SET updated_at='0001-01-01T00:00:00Z'"},
		{"both-zero", "UPDATE invitation_codes SET created_at='0001-01-01T00:00:00Z',updated_at='0001-01-01T00:00:00Z'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign-3556", Name: "Test", Scope: domain.CampaignScopePublic}, "operator"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.CreateInvitationCodeWithAudit(ctx, domain.InvitationCode{Code: "invite-3556", CampaignID: "campaign-3556", Enabled: true}, "operator"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, tc.query); err != nil {
				t.Fatal(err)
			}
			if _, err := s.GetInvitationCode(ctx, "invite-3556"); err == nil {
				t.Fatal("zero lifecycle timestamp accepted")
			}
		})
	}
}
