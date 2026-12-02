package admin

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type capRead5786 struct{ ReadStore }

func (capRead5786) CreateOwnerCampaignWithAuditKey(context.Context, common.Address, domain.Campaign, string, string) (domain.Campaign, error) {
	return domain.Campaign{}, nil
}
func (capRead5786) UpdateOwnerCampaignWithAuditCASKey(context.Context, common.Address, domain.Campaign, string, string, string) (domain.Campaign, error) {
	return domain.Campaign{}, nil
}
func (capRead5786) DisableOwnerCampaignWithAuditKey(context.Context, common.Address, string, string, string) error {
	return nil
}

func TestIter5786OwnerCampaignCapabilitiesDoNotClaimUnsupportedAtomicPath(t *testing.T) {
	memory := NewInMemoryAdminService()
	for _, op := range []string{"create", "update", "disable"} {
		if !memory.OwnerCampaignMutationAvailable(op, false, false) || memory.OwnerCampaignMutationAvailable(op, true, false) || memory.OwnerCampaignMutationAvailable(op, false, true) {
			t.Fatalf("memory capability mismatch for %s", op)
		}
	}
	if memory.OwnerCampaignMutationAvailable("unknown", false, false) {
		t.Fatal("unknown mutation supported")
	}

	missing := NewSQLiteReadAdminService(&capRead5786{})
	for _, op := range []string{"create", "update", "disable"} {
		if missing.OwnerCampaignMutationAvailable(op, false, false) {
			t.Fatalf("pretended %s supported without unkeyed transactional writer", op)
		}
	}
	if !missing.OwnerCampaignMutationAvailable("create", true, false) || !missing.OwnerCampaignMutationAvailable("update", true, true) || !missing.OwnerCampaignMutationAvailable("disable", true, false) {
		t.Fatal("keyed writer capability not advertised")
	}
	if missing.OwnerCampaignMutationAvailable("update", true, false) || missing.OwnerCampaignMutationAvailable("disable", true, true) || missing.OwnerCampaignMutationAvailable("create", true, true) {
		t.Fatal("invalid keyed version combination advertised")
	}
}
