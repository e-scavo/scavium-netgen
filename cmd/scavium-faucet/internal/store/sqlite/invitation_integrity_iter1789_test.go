package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter1789: SQLite's truthiness permits enabled=2 and coercible storage
// classes. The mutation must not consume a malformed invitation.
func TestInvitation1789RejectsNonCanonicalMetadata(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"enabled-two", `UPDATE invitation_codes SET enabled=2`},
		{"enabled-negative", `UPDATE invitation_codes SET enabled=-1`},
		{"enabled-real", `UPDATE invitation_codes SET enabled=1.5`},
		{"created-blob", `UPDATE invitation_codes SET created_at=X'32303236'`},
		{"updated-blob", `UPDATE invitation_codes SET updated_at=X'32303236'`},
		{"campaign-blob", `UPDATE invitation_codes SET campaign_id=X'313233'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign-1789", Name: "Test", Scope: domain.CampaignScopePublic}, "operator"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.CreateInvitationCodeWithAudit(ctx, domain.InvitationCode{Code: "invite-1789", CampaignID: "campaign-1789", Enabled: true}, "operator"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(tc.sql); err != nil {
				t.Fatal(err)
			}
			var before, after string
			const snapshot = `SELECT quote(uses)||':'||quote(updated_at)||':'||quote(enabled)||':'||quote(campaign_id)||':'||quote(created_at) FROM invitation_codes WHERE code='invite-1789'`
			if err := s.db.QueryRow(snapshot).Scan(&before); err != nil {
				t.Fatal(err)
			}
			if err := s.ConsumeInvitationCode(ctx, "invite-1789"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("corrupt invitation consumed: %v", err)
			}
			if err := s.db.QueryRow(snapshot).Scan(&after); err != nil {
				t.Fatal(err)
			}
			if before != after {
				t.Fatalf("corrupt invitation mutated: %s -> %s", before, after)
			}
		})
	}
}

// Iter1790: the read API must not turn invalid persisted flags and counters
// into valid campaign permissions. Historical readers must fail closed.
func TestInvitation1790GetRejectsCorruptCountersAndChronology(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"enabled-two", `UPDATE invitation_codes SET enabled=2`},
		{"uses-negative", `UPDATE invitation_codes SET uses=-1`},
		{"max-negative", `UPDATE invitation_codes SET max_uses=-1`},
		{"exceeded-max", `UPDATE invitation_codes SET uses=2,max_uses=1`},
		{"reversed-chronology", `UPDATE invitation_codes SET created_at='2999-01-01T00:00:00Z'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign-1790", Name: "Test", Scope: domain.CampaignScopePublic}, "operator"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.CreateInvitationCodeWithAudit(ctx, domain.InvitationCode{Code: "invite-1790", CampaignID: "campaign-1790", Enabled: true}, "operator"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(tc.sql); err != nil {
				t.Fatal(err)
			}
			if _, err := s.GetInvitationCode(ctx, "invite-1790"); err == nil {
				t.Fatal("corrupt invitation returned")
			}
		})
	}
}
