package admin

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

type cancelOnNthErr3987 struct {
	context.Context
	count     atomic.Int32
	threshold int32
}

func (c *cancelOnNthErr3987) Err() error {
	if c.count.Add(1) >= c.threshold {
		return context.Canceled
	}
	return nil
}
func (c *cancelOnNthErr3987) Deadline() (time.Time, bool) { return time.Time{}, false }

func TestOwner3987EmptyPageMustNotSucceedAfterCancellation(t *testing.T) {
	s := NewInMemoryAdminService()
	owner := common.HexToAddress("0x123")
	// The first checks pass, but cancellation occurs just before the empty
	// page is returned. A successful empty page must not mask cancellation.
	ctx := &cancelOnNthErr3987{Context: context.Background(), threshold: 4}
	rows, err := s.ListOwnerCampaigns(ctx, owner, 10, 100)
	if !errors.Is(err, context.Canceled) || rows != nil {
		t.Fatalf("rows=%v err=%v checks=%d", rows, err, ctx.count.Load())
	}
}
