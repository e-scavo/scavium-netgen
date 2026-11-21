package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type zeroOwnerAtomicStoreIter1293 struct {
	ownerReadOnlyIter1287
	called int
}

func (s *zeroOwnerAtomicStoreIter1293) CreateOwnerCampaignWithAudit(_ context.Context, _ common.Address, _ domain.Campaign, _ string) (domain.Campaign, error) {
	s.called++
	return domain.Campaign{}, nil
}
func (s *zeroOwnerAtomicStoreIter1293) UpdateOwnerCampaignWithAudit(_ context.Context, _ common.Address, _ domain.Campaign, _ string) (domain.Campaign, error) {
	s.called++
	return domain.Campaign{}, nil
}
func (s *zeroOwnerAtomicStoreIter1293) DisableOwnerCampaignWithAudit(_ context.Context, _ common.Address, _, _ string) error {
	s.called++
	return nil
}

func TestZeroOwnerMutationsFailBeforeAtomicStoreIter1293(t *testing.T) {
	ctx := context.Background()
	zero := common.Address{}
	req := CampaignRequest{ID: "zero", Name: "Zero", TokenID: "token"}
	store := &zeroOwnerAtomicStoreIter1293{}
	svc := NewSQLiteReadAdminService(store)
	if _, err := svc.CreateOwnerCampaign(ctx, zero, req, "actor"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("create: %v", err)
	}
	if _, err := svc.UpdateOwnerCampaign(ctx, zero, "zero", req, "actor"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update: %v", err)
	}
	if err := svc.DisableOwnerCampaign(ctx, zero, "zero", "actor"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("disable: %v", err)
	}
	if store.called != 0 {
		t.Fatalf("zero owner reached atomic store %d times", store.called)
	}
	mem := NewInMemoryAdminService()
	if _, err := mem.CreateOwnerCampaign(ctx, zero, req, "actor"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("memory create: %v", err)
	}
	if _, err := mem.UpdateOwnerCampaign(ctx, zero, "zero", req, "actor"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("memory update: %v", err)
	}
}
