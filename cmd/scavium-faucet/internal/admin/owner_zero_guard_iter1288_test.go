package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwnerZeroIdentityCannotListOrDisableUnownedCampaignIter1288(t *testing.T) {
	svc := NewInMemoryAdminService()
	svc.mu.Lock()
	svc.campaigns["unowned"] = domain.Campaign{ID: "unowned", Enabled: true}
	svc.mu.Unlock()
	zero := common.Address{}
	if _, err := svc.ListOwnerCampaigns(context.Background(), zero, 10, 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("list zero owner: %v", err)
	}
	if err := svc.DisableOwnerCampaign(context.Background(), zero, "unowned", "actor"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("disable zero owner: %v", err)
	}
	svc.mu.RLock()
	enabled := svc.campaigns["unowned"].Enabled
	svc.mu.RUnlock()
	if !enabled {
		t.Fatal("zero owner disabled unowned campaign")
	}
	readSvc := NewSQLiteReadAdminService(ownerReadOnlyIter1287{})
	if _, err := readSvc.ListOwnerCampaigns(context.Background(), zero, 10, 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("sqlite adapter list zero owner: %v", err)
	}
}
