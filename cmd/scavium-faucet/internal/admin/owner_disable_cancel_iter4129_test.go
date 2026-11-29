package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

type ownerDisableIgnoringContext4129 struct {
	ReadStore
	calls int
}

func (s *ownerDisableIgnoringContext4129) DisableOwnerCampaignWithAudit(_ context.Context, _ common.Address, _, _ string) error {
	s.calls++
	return nil
}
func TestOwnerDisable4129CancellationBeforeAdapter(t *testing.T) {
	adapter := &ownerDisableIgnoringContext4129{}
	svc := NewSQLiteReadAdminService(adapter)
	owner := common.HexToAddress("0x123")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := svc.DisableOwnerCampaign(ctx, owner, "campaign4129", "owner"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	if adapter.calls != 0 {
		t.Fatal("adapter invoked after cancellation")
	}
	if err := svc.DisableOwnerCampaign(context.Background(), owner, "campaign4129", "owner"); err != nil {
		t.Fatalf("active: %v", err)
	}
	if adapter.calls != 1 {
		t.Fatalf("calls=%d", adapter.calls)
	}
}
