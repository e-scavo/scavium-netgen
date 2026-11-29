package admin

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Iter3994: admin listing must honor cancellation at both the empty-page
// and populated-page return boundaries, not only before sorting.
func TestAdmin3994ListCampaignsCancellationBoundaries(t *testing.T) {
	s := NewInMemoryAdminService()
	for _, threshold := range []int32{1, 2} {
		ctx := &cancelOnNthErr3987{Context: context.Background(), threshold: threshold}
		rows, err := s.ListCampaigns(ctx, 10, 100)
		if !errors.Is(err, context.Canceled) || rows != nil {
			t.Fatalf("empty threshold=%d rows=%v err=%v", threshold, rows, err)
		}
	}
	// An empty page without cancellation remains a successful empty slice.
	rows, err := s.ListCampaigns(context.Background(), 10, 100)
	if err != nil || len(rows) != 0 {
		t.Fatalf("valid empty page: %v %v", rows, err)
	}
	// The populated-page case must check cancellation at the final return.
	s.campaigns["one"] = domain.Campaign{ID: "one"}
	ctx := &cancelOnNthErr3987{Context: context.Background(), threshold: 2}
	rows, err = s.ListCampaigns(ctx, 10, 0)
	if !errors.Is(err, context.Canceled) || rows != nil {
		t.Fatalf("populated rows=%v err=%v", rows, err)
	}
}
