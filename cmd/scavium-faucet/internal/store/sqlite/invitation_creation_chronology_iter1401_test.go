package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestInvitation1401CreationUsesServerChronology(t *testing.T) {
	for _, delta := range []time.Duration{-365 * 24 * time.Hour, 365 * 24 * time.Hour} {
		t.Run(delta.String(), func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign-1401", Name: "test", Scope: domain.CampaignScopePublic}, "operator")
			if err != nil {
				t.Fatal(err)
			}
			forged := time.Now().UTC().Add(delta)
			before := time.Now().UTC().Add(-time.Second)
			got, err := s.CreateInvitationCodeWithAudit(ctx, domain.InvitationCode{Code: "invite-1401", CampaignID: "campaign-1401", CreatedAt: forged, UpdatedAt: forged}, "operator")
			if err != nil {
				t.Fatal(err)
			}
			if got.CreatedAt.Before(before) || got.CreatedAt.After(time.Now().UTC().Add(time.Second)) {
				t.Fatalf("forged creation time persisted: %v", got.CreatedAt)
			}
			if !got.CreatedAt.Equal(got.UpdatedAt) {
				t.Fatalf("invitation chronology diverged: %v %v", got.CreatedAt, got.UpdatedAt)
			}
		})
	}
}
