package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwner3981CanceledFallbackMutationsAreAtomic(t *testing.T) {
	s := NewInMemoryAdminService()
	owner := common.HexToAddress("0x123")
	s.dynamicTokens["source"] = domain.FaucetTokenCatalogEntry{ID: "source", OwnerAddress: owner, Enabled: true}
	req := CampaignRequest{ID: "ctx-3981", Name: "initial", TokenID: "source", Scope: "public", Enabled: true}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.CreateOwnerCampaign(canceled, owner, req, "actor"); !errors.Is(err, context.Canceled) {
		t.Fatalf("create canceled: %v", err)
	}
	if _, err := s.ListOwnerCampaigns(canceled, owner, 10, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("list canceled: %v", err)
	}
	if _, err := s.CreateOwnerCampaign(nil, owner, req, "actor"); err == nil {
		t.Fatal("nil context accepted")
	}
	if _, err := s.CreateOwnerCampaign(context.Background(), owner, req, "actor"); err != nil {
		t.Fatal(err)
	}
	req.Name = "modified"
	if _, err := s.UpdateOwnerCampaign(canceled, owner, req.ID, req, "actor"); !errors.Is(err, context.Canceled) {
		t.Fatalf("update canceled: %v", err)
	}
	if err := s.DisableOwnerCampaign(canceled, owner, req.ID, "actor"); !errors.Is(err, context.Canceled) {
		t.Fatalf("disable canceled: %v", err)
	}
	rows, err := s.ListCampaigns(context.Background(), 10, 0)
	if err != nil || len(rows) != 1 || rows[0].Name != "initial" || !rows[0].Enabled {
		t.Fatalf("mutated on cancellation: %v %v", rows, err)
	}
	audit, err := s.RecentAuditLog(context.Background(), 10)
	if err != nil || len(audit) != 1 {
		t.Fatalf("unexpected audits: %v %v", audit, err)
	}
}
