package sqlite

import (
	"context"
	"errors"
	"math"
	"sync"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestInvitation1785RejectsCorruptAndOverflowCounters(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"negative-uses", `UPDATE invitation_codes SET uses=-1`},
		{"blob-uses", `UPDATE invitation_codes SET uses=X'31'`},
		{"real-uses", `UPDATE invitation_codes SET uses=1.5`},
		{"overflow-uses", `UPDATE invitation_codes SET uses=9223372036854775807`},
		{"negative-max", `UPDATE invitation_codes SET max_uses=-1`},
		{"blob-max", `UPDATE invitation_codes SET max_uses=X'30'`},
		{"real-max", `UPDATE invitation_codes SET max_uses=2.5`},
		{"blob-enabled", `UPDATE invitation_codes SET enabled=X'31'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign-1785", Name: "Test", Scope: domain.CampaignScopePublic, Enabled: true}, "operator"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.CreateInvitationCodeWithAudit(ctx, domain.InvitationCode{Code: "invite-1785", CampaignID: "campaign-1785", Enabled: true}, "operator"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(tc.mutation); err != nil {
				t.Fatal(err)
			}
			var before string
			if err := s.db.QueryRow(`SELECT quote(uses)||':'||quote(max_uses)||':'||quote(enabled)||':'||quote(updated_at) FROM invitation_codes`).Scan(&before); err != nil {
				t.Fatal(err)
			}
			if err := s.ConsumeInvitationCode(ctx, "invite-1785"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("corrupt counter accepted: %v", err)
			}
			var after string
			if err := s.db.QueryRow(`SELECT quote(uses)||':'||quote(max_uses)||':'||quote(enabled)||':'||quote(updated_at) FROM invitation_codes`).Scan(&after); err != nil {
				t.Fatal(err)
			}
			if before != after {
				t.Fatalf("corrupt row mutated: %s -> %s", before, after)
			}
		})
	}
}

func TestInvitation1786UnlimitedCounterBoundary(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign-1786", Name: "Test", Scope: domain.CampaignScopePublic, Enabled: true}, "operator"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateInvitationCodeWithAudit(ctx, domain.InvitationCode{Code: "invite-1786", CampaignID: "campaign-1786", Enabled: true}, "operator"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE invitation_codes SET uses=?`, int64(math.MaxInt64-1)); err != nil {
		t.Fatal(err)
	}
	if err := s.ConsumeInvitationCode(ctx, "invite-1786"); err != nil {
		t.Fatalf("max-1 rejected: %v", err)
	}
	if err := s.ConsumeInvitationCode(ctx, "invite-1786"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("overflow accepted: %v", err)
	}
	var uses int64
	if err := s.db.QueryRow(`SELECT uses FROM invitation_codes`).Scan(&uses); err != nil || uses != math.MaxInt64 {
		t.Fatalf("uses=%d err=%v", uses, err)
	}
}

func TestInvitation1787SeparateConnectionsRespectSingleUse(t *testing.T) {
	path := t.TempDir() + "/shared-invitations.db"
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	if _, err := first.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign-1787", Name: "Test", Scope: domain.CampaignScopePublic, Enabled: true}, "operator"); err != nil {
		t.Fatal(err)
	}
	if _, err := first.CreateInvitationCodeWithAudit(ctx, domain.InvitationCode{Code: "invite-1787", CampaignID: "campaign-1787", MaxUses: 1, Enabled: true}, "operator"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, s := range []*Store{first, second} {
		wg.Add(1)
		go func(s *Store) { defer wg.Done(); results <- s.ConsumeInvitationCode(ctx, "invite-1787") }(s)
	}
	wg.Wait()
	close(results)
	success, exhausted := 0, 0
	for err := range results {
		if err == nil {
			success++
		} else if errors.Is(err, ErrNotFound) {
			exhausted++
		} else {
			t.Fatalf("unexpected concurrent error: %v", err)
		}
	}
	if success != 1 || exhausted != 1 {
		t.Fatalf("success=%d exhausted=%d", success, exhausted)
	}
	var uses int64
	if err := first.db.QueryRow(`SELECT uses FROM invitation_codes WHERE code='invite-1787'`).Scan(&uses); err != nil || uses != 1 {
		t.Fatalf("uses=%d err=%v", uses, err)
	}
}
