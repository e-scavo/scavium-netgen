package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Administrative compensation must not erase a possibly consumed or corrupt invitation.
func TestInvitation4606RollbackFailsClosedOnCorruptCounters(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"text-invalid", `UPDATE invitation_codes SET uses='invalid'`},
		{"blob-zero", `UPDATE invitation_codes SET uses=X'30'`},
		{"real-fraction", `UPDATE invitation_codes SET uses=0.5`},
		{"negative-limit", `UPDATE invitation_codes SET max_uses=-1`},
		{"noncanonical-enabled", `UPDATE invitation_codes SET enabled=2`},
		{"blob-campaign", `UPDATE invitation_codes SET campaign_id=X'31'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign-4606", Name: "Test", Scope: domain.CampaignScopePublic, Enabled: true}, "operator"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.CreateInvitationCodeWithAudit(ctx, domain.InvitationCode{Code: "invite-4606", CampaignID: "campaign-4606", Enabled: true}, "operator"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(tc.mutation); err != nil {
				t.Fatal(err)
			}
			if err := s.DeleteInvitationCode(ctx, "invite-4606"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("corrupt invitation deleted: %v", err)
			}
			var count int
			if err := s.db.QueryRow(`SELECT count(*) FROM invitation_codes WHERE code='invite-4606'`).Scan(&count); err != nil || count != 1 {
				t.Fatalf("row count=%d err=%v", count, err)
			}
		})
	}
}

// Iter4607: the defensive predicate must preserve ordinary administrative rollback.
func TestInvitation4607RollbackUnusedCodeStillWorks(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign-4607", Name: "Test", Scope: domain.CampaignScopePublic, Enabled: true}, "operator"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateInvitationCode(ctx, domain.InvitationCode{Code: "invite-4607", CampaignID: "campaign-4607", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteInvitationCode(ctx, "invite-4607"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteInvitationCode(ctx, "invite-4607"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("duplicate delete: %v", err)
	}
}
