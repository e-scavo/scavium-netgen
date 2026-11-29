package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type ownerCreateIgnoringContext4130 struct {
	ReadStore
	calls int
}

func (s *ownerCreateIgnoringContext4130) CreateOwnerCampaignWithAudit(_ context.Context, _ common.Address, c domain.Campaign, _ string) (domain.Campaign, error) {
	s.calls++
	return c, nil
}
func TestOwnerCreate4130CancellationBeforeAdapter(t *testing.T) {
	adapter := &ownerCreateIgnoringContext4130{}
	svc := NewSQLiteReadAdminService(adapter)
	owner := common.HexToAddress("0x123")
	req := CampaignRequest{ID: "campaign4130", Name: "campaign", TokenID: "token", Scope: "public", Enabled: true}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := svc.CreateOwnerCampaign(ctx, owner, req, "owner"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	if adapter.calls != 0 {
		t.Fatal("adapter invoked after cancellation")
	}
	if _, err := svc.CreateOwnerCampaign(context.Background(), owner, req, "owner"); err != nil {
		t.Fatalf("active: %v", err)
	}
	if adapter.calls != 1 {
		t.Fatalf("calls=%d", adapter.calls)
	}
}
