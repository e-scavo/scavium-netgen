package admin

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Iter4868-4870: fallback owner-campaign versions must advance across update
// and disable even when the clock is behind the stored version.
func TestOwner4868FallbackCampaignVersionMonotonic(t *testing.T) {
	ctx := context.Background()
	s := NewInMemoryAdminService()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	base := time.Date(2032, 1, 1, 0, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return base }
	token := TokenRequest{ID: "owner4868", Symbol: "OWN", Name: "Owned", Type: string(domain.TokenTypeERC20), Address: "0x3333333333333333333333333333333333333333", Decimals: 18, AmountWei: "100", Enabled: true, OwnerAddress: owner.Hex()}
	if _, err := s.CreateToken(ctx, token, "operator"); err != nil {
		t.Fatal(err)
	}
	req := CampaignRequest{ID: "campaign4868", Name: "Owned", TokenID: token.ID, Scope: "public", Enabled: true}
	created, err := s.CreateOwnerCampaign(ctx, owner, req, "owner")
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return base.Add(-time.Hour) }
	req.Name = "Updated"
	updated, err := s.UpdateOwnerCampaign(ctx, owner, req.ID, req, "owner")
	if err != nil {
		t.Fatal(err)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) {
		t.Fatalf("update regressed: %s <= %s", updated.UpdatedAt, created.UpdatedAt)
	}
	if err := s.DisableOwnerCampaign(ctx, owner, req.ID, "owner"); err != nil {
		t.Fatal(err)
	}
	rows, err := s.ListOwnerCampaigns(ctx, owner, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Enabled || !rows[0].UpdatedAt.After(updated.UpdatedAt) {
		t.Fatalf("disable regressed: %+v", rows)
	}
}

// Iter4871-4872: generic administrative campaigns use the same monotonic
// fallback version rule. Repeated disable is rejected, matching SQLite.
func TestCampaign4871FallbackVersionMonotonic(t *testing.T) {
	ctx := context.Background()
	s := NewInMemoryAdminService()
	base := time.Date(2032, 1, 1, 0, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return base }
	req := CampaignRequest{ID: "generic4871", Name: "Generic", TokenID: "SCAV", Scope: "public", Enabled: false}
	created, err := s.CreateCampaign(ctx, req, "operator")
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return base.Add(-time.Hour) }
	req.Name = "Updated"
	updated, err := s.UpdateCampaign(ctx, req.ID, req, "operator")
	if err != nil {
		t.Fatal(err)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) {
		t.Fatalf("update version %v <= %v", updated.UpdatedAt, created.UpdatedAt)
	}
	// This fixture intentionally creates a disabled campaign. Simulate an
	// authorized activation before testing its first disable transition.
	current := s.campaigns[req.ID]
	current.Enabled = true
	s.campaigns[req.ID] = current
	if err := s.DisableCampaign(ctx, req.ID, "operator"); err != nil {
		t.Fatal(err)
	}
	rows, err := s.ListCampaigns(ctx, 10, 0)
	if err != nil || len(rows) != 1 {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
	first := rows[0].UpdatedAt
	if !first.After(updated.UpdatedAt) {
		t.Fatal("disable regressed")
	}
	if err := s.DisableCampaign(ctx, req.ID, "operator"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("repeated disable: %v", err)
	}
	rows, err = s.ListCampaigns(ctx, 10, 0)
	if err != nil || !rows[0].UpdatedAt.Equal(first) {
		t.Fatalf("repeat disable regressed: %+v %v", rows, err)
	}
}
