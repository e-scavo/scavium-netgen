package sqlite

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestInvitation4567CanonicalLifecycle(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "campaign4567", Name: "Campaign", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	valid := domain.InvitationCode{Code: "invite4567", CampaignID: campaign.ID, Enabled: true, MaxUses: 2}
	for _, inv := range []domain.InvitationCode{{Code: " invite4567", CampaignID: campaign.ID}, {Code: "invite4567", CampaignID: " campaign4567"}} {
		if _, err := s.CreateInvitationCode(ctx, inv); err == nil {
			t.Fatalf("noncanonical invite accepted: %+v", inv)
		}
	}
	if _, err := s.CreateInvitationCode(ctx, valid); err != nil {
		t.Fatal(err)
	}
	for _, alias := range []string{" invite4567", "invite4567 ", ""} {
		if _, err := s.GetInvitationCode(ctx, alias); !errors.Is(err, ErrNotFound) {
			t.Fatalf("get alias %q: %v", alias, err)
		}
		if err := s.ConsumeInvitationCode(ctx, alias); !errors.Is(err, ErrNotFound) {
			t.Fatalf("consume alias %q: %v", alias, err)
		}
		if err := s.DeleteInvitationCode(ctx, alias); !errors.Is(err, ErrNotFound) {
			t.Fatalf("delete alias %q: %v", alias, err)
		}
	}
	inv, err := s.GetInvitationCode(ctx, valid.Code)
	if err != nil || inv.Uses != 0 {
		t.Fatalf("invitation mutated: %+v %v", inv, err)
	}
	if err := s.ConsumeInvitationCode(ctx, valid.Code); err != nil {
		t.Fatal(err)
	}
	inv, err = s.GetInvitationCode(ctx, valid.Code)
	if err != nil || inv.Uses != 1 {
		t.Fatalf("consume valid: %+v %v", inv, err)
	}
}
