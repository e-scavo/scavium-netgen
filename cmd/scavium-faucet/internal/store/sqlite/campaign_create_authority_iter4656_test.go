package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaign4656CreateAuthorityErrorParity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "campaign4656", Name: "Campaign", TokenID: "missing4656", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); !errors.Is(err, ErrAuthorityRevalidationRequired) {
		t.Fatalf("direct create: expected authority error, got %v", err)
	}
	if _, err := s.CreateCampaignWithAudit(ctx, campaign, "operator4656"); !errors.Is(err, ErrAuthorityRevalidationRequired) {
		t.Fatalf("audited create: expected authority error, got %v", err)
	}
	if _, err := s.GetCampaign(ctx, campaign.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("rejected campaign persisted: %v", err)
	}
}
