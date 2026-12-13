package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter3648: direct invitation redemption must respect administrative campaign
// disablement, not only the approval transaction's campaign checks.
func TestInvitation3648DirectConsumeDisabledCampaign(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "admin-invite.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	c := domain.Campaign{ID: "admin-invite-3648", Name: "Admin invite", Scope: domain.CampaignScopeInvite, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err = s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	inv := domain.InvitationCode{Code: "ADMIN-3648", CampaignID: c.ID, MaxUses: 2, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err = s.CreateInvitationCode(ctx, inv); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableCampaign(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.ConsumeInvitationCode(ctx, inv.Code); !errors.Is(err, ErrNotFound) {
		t.Fatalf("disabled campaign redeemed invitation: %v", err)
	}
	stored, err := s.GetInvitationCode(ctx, inv.Code)
	if err != nil || stored.Uses != 0 {
		t.Fatalf("uses=%d err=%v", stored.Uses, err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, true); err != nil {
		t.Fatal(err)
	}
	if err = s.ConsumeInvitationCode(ctx, inv.Code); err != nil {
		t.Fatalf("reenabled campaign cannot redeem: %v", err)
	}
	stored, err = s.GetInvitationCode(ctx, inv.Code)
	if err != nil || stored.Uses != 1 {
		t.Fatalf("uses=%d err=%v", stored.Uses, err)
	}
}

// Iter3649: administrative disablement and direct redemption must serialize:
// a redemption may win before disablement, but never after it has committed.
func TestInvitation3649ConcurrentDisableAndConsume(t *testing.T) {
	for i := 0; i < 20; i++ {
		s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "admin-race.db"))
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		now := time.Now().UTC()
		c := domain.Campaign{ID: "admin-race", Name: "Race", Scope: domain.CampaignScopeInvite, Enabled: true, CreatedAt: now, UpdatedAt: now}
		if _, err = s.CreateCampaign(ctx, c); err != nil {
			t.Fatal(err)
		}
		inv := domain.InvitationCode{Code: "RACE", CampaignID: c.ID, MaxUses: 1, Enabled: true, CreatedAt: now, UpdatedAt: now}
		if _, err = s.CreateInvitationCode(ctx, inv); err != nil {
			t.Fatal(err)
		}
		gate := make(chan struct{})
		results := make(chan error, 2)
		go func() { <-gate; results <- s.DisableCampaign(ctx, c.ID) }()
		go func() { <-gate; results <- s.ConsumeInvitationCode(ctx, inv.Code) }()
		close(gate)
		a, b := <-results, <-results
		for _, e := range []error{a, b} {
			if e != nil && !errors.Is(e, ErrNotFound) {
				t.Fatalf("unexpected concurrent error: %v", e)
			}
		}
		stored, err := s.GetInvitationCode(ctx, inv.Code)
		if err != nil || stored.Uses > 1 {
			t.Fatalf("uses=%d err=%v", stored.Uses, err)
		}
		if err = s.ConsumeInvitationCode(ctx, inv.Code); !errors.Is(err, ErrNotFound) {
			t.Fatalf("post-disable consume=%v", err)
		}
		s.Close()
	}
}
