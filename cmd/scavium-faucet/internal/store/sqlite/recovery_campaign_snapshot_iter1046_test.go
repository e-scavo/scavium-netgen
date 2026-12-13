package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestInventoryAndCampaignReaders1046RejectInvalidContext(t *testing.T) {
	var absent *Store
	if _, err := absent.ListPendingTransactions(context.Background(), 1); err == nil {
		t.Fatal("nil pending inventory")
	}
	if _, err := absent.GetRuntimePolicy(context.Background()); err == nil {
		t.Fatal("nil runtime policy")
	}
	if _, err := absent.GetCampaign(context.Background(), "x"); err == nil {
		t.Fatal("nil campaign")
	}
	if _, err := absent.ListCampaigns(context.Background(), 1, 0); err == nil {
		t.Fatal("nil campaigns")
	}
	if _, err := absent.CreateCampaign(context.Background(), domain.Campaign{}); err == nil {
		t.Fatal("nil campaign create")
	}
	if _, err := absent.UpdateCampaign(context.Background(), domain.Campaign{}); err == nil {
		t.Fatal("nil campaign update")
	}
	s := openTempStore(t)
	defer s.Close()
	if _, err := s.ListPendingTransactions(nil, 1); err == nil {
		t.Fatal("nil pending context")
	}
	if _, err := s.GetRuntimePolicy(nil); err == nil {
		t.Fatal("nil runtime context")
	}
	if _, err := s.GetCampaign(nil, "x"); err == nil {
		t.Fatal("nil get context")
	}
	if _, err := s.ListCampaigns(nil, 1, 0); err == nil {
		t.Fatal("nil list context")
	}
	if _, err := s.CreateCampaign(nil, domain.Campaign{}); err == nil {
		t.Fatal("nil create context")
	}
	if _, err := s.UpdateCampaign(nil, domain.Campaign{}); err == nil {
		t.Fatal("nil update context")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.ListPendingTransactions(ctx, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("pending cancelled: %v", err)
	}
	if _, err := s.GetCampaign(ctx, "x"); !errors.Is(err, context.Canceled) {
		t.Fatalf("campaign cancelled: %v", err)
	}
}

func TestDirectCampaignUpdate1046ReturnsCommittedSnapshot(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	c := domain.Campaign{ID: "snapshot-1046", Name: "original", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	c.Name = "updated"
	c.CreatedAt = now.Add(-24 * time.Hour)
	got, err := s.UpdateCampaign(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "updated" || !got.CreatedAt.Equal(now) {
		t.Fatalf("incorrect persisted snapshot: %+v", got)
	}
	persisted, err := s.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.Name != got.Name || !persisted.CreatedAt.Equal(got.CreatedAt) {
		t.Fatalf("snapshot differs: %+v %+v", got, persisted)
	}
}
