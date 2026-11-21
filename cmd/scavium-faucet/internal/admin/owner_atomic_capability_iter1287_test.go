package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// A read-only adapter must never turn an owner operation into a generic
// administrative write without an owner predicate at the SQL write boundary.
type ownerReadOnlyIter1287 struct{ ReadStore }

func TestOwnerCampaignMutationsRequireAtomicStoreIter1287(t *testing.T) {
	svc := NewSQLiteReadAdminService(ownerReadOnlyIter1287{})
	owner := common.HexToAddress("0x0000000000000000000000000000000000000123")
	req := CampaignRequest{ID: "campaign", Name: "Campaign", TokenID: "owner-token"}
	if _, err := svc.CreateOwnerCampaign(context.Background(), owner, req, "owner"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("create: got %v", err)
	}
	if _, err := svc.UpdateOwnerCampaign(context.Background(), owner, "campaign", req, "owner"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("update: got %v", err)
	}
	if err := svc.DisableOwnerCampaign(context.Background(), owner, "campaign", "owner"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("disable: got %v", err)
	}
}
