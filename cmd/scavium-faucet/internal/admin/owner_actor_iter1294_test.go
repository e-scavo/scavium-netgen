package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// An unauditable owner mutation must be rejected before a permissive store is called.
func TestOwnerMutation1294RequiresNonBlankActor(t *testing.T) {
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000001234")
	req := CampaignRequest{ID: "campaign", Name: "Campaign", TokenID: "token"}
	store := &zeroOwnerAtomicStoreIter1293{}
	svc := NewSQLiteReadAdminService(store)
	for _, actor := range []string{"", " \t "} {
		if _, err := svc.CreateOwnerCampaign(ctx, owner, req, actor); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("create actor %q: %v", actor, err)
		}
		if _, err := svc.UpdateOwnerCampaign(ctx, owner, req.ID, req, actor); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("update actor %q: %v", actor, err)
		}
		if err := svc.DisableOwnerCampaign(ctx, owner, req.ID, actor); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("disable actor %q: %v", actor, err)
		}
	}
	if store.called != 0 {
		t.Fatalf("unaudited mutation reached store: %d", store.called)
	}
	mem := NewInMemoryAdminService()
	if _, err := mem.CreateOwnerCampaign(ctx, owner, req, "  "); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("memory create: %v", err)
	}
	if _, err := mem.UpdateOwnerCampaign(ctx, owner, req.ID, req, "  "); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("memory update: %v", err)
	}
	if err := mem.DisableOwnerCampaign(ctx, owner, req.ID, "  "); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("memory disable: %v", err)
	}
}
