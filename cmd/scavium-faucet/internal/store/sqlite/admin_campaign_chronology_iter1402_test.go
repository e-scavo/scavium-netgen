package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestAdminCampaign1402CreationUsesServerChronology(t *testing.T) {
	for _, delta := range []time.Duration{-365 * 24 * time.Hour, 365 * 24 * time.Hour} {
		t.Run(delta.String(), func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			forged := time.Now().UTC().Add(delta)
			before := time.Now().UTC().Add(-time.Second)
			got, err := s.CreateCampaignWithAudit(context.Background(), domain.Campaign{ID: "campaign-1402", Name: "test", Scope: domain.CampaignScopePublic, CreatedAt: forged, UpdatedAt: forged}, "operator")
			if err != nil {
				t.Fatal(err)
			}
			if got.CreatedAt.Before(before) || got.CreatedAt.After(time.Now().UTC().Add(time.Second)) {
				t.Fatalf("forged creation timestamp: %v", got.CreatedAt)
			}
			if !got.CreatedAt.Equal(got.UpdatedAt) {
				t.Fatalf("creation chronology mismatch: %v %v", got.CreatedAt, got.UpdatedAt)
			}
		})
	}
}
