package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter3992: a valid empty page must remain successful, but cancellation at
// the final empty-page boundary must not be hidden by that fast path.
func TestOwner3992EmptyPageCancellationBoundary(t *testing.T) {
	s := NewInMemoryAdminService()
	owner := common.HexToAddress("0x123")
	rows, err := s.ListOwnerCampaigns(context.Background(), owner, 5, 100)
	if err != nil || len(rows) != 0 {
		t.Fatalf("valid empty page: rows=%v err=%v", rows, err)
	}
	for _, threshold := range []int32{1, 2, 3, 4} {
		ctx := &cancelOnNthErr3987{Context: context.Background(), threshold: threshold}
		rows, err := s.ListOwnerCampaigns(ctx, owner, 5, 100)
		if !errors.Is(err, context.Canceled) || rows != nil {
			t.Fatalf("threshold=%d rows=%v err=%v", threshold, rows, err)
		}
	}
}
