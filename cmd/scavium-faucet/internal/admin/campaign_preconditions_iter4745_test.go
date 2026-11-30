package admin

import (
	"context"
	"errors"
	"testing"
)

func TestCampaign4745UnsupportedBodyPreconditionsFailClosed(t *testing.T) {
	req := CampaignRequest{ID: "iter4745", TokenID: "native", Enabled: true}
	memory := NewInMemoryAdminService()
	sqlite := NewSQLiteReadAdminService(nil)
	_ = memory
	_ = sqlite
	_ = req
	for _, field := range []string{"request_key", "expected_updated_at"} {
		r := req
		if field == "request_key" {
			r.RequestKey = "replay-4745"
		} else {
			r.ExpectedUpdatedAt = "2026-11-29T00:00:00Z"
		}
		for _, name := range []string{"memory", "sqlite"} {
			t.Run(field+"/"+name, func(t *testing.T) {
				if name == "memory" {
					if _, err := memory.CreateCampaign(context.Background(), r, "actor"); !errors.Is(err, ErrAtomicAuditRequired) {
						t.Fatalf("create: %v", err)
					}
					if _, err := memory.UpdateCampaign(context.Background(), r.ID, r, "actor"); !errors.Is(err, ErrAtomicAuditRequired) {
						t.Fatalf("update: %v", err)
					}
				} else {
					if _, err := sqlite.CreateCampaign(context.Background(), r, "actor"); !errors.Is(err, ErrAtomicAuditRequired) {
						t.Fatalf("create: %v", err)
					}
					if _, err := sqlite.UpdateCampaign(context.Background(), r.ID, r, "actor"); !errors.Is(err, ErrAtomicAuditRequired) {
						t.Fatalf("update: %v", err)
					}
				}
			})
		}
	}
}

func TestCampaign4746RejectedPreconditionsPreserveExistingState(t *testing.T) {
	s := NewInMemoryAdminService()
	ctx := context.Background()
	initial := CampaignRequest{ID: "iter4746", Name: "original", Scope: "public", TokenID: "native", Enabled: true}
	created, err := s.CreateCampaign(ctx, initial, "actor")
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"request_key", "expected_updated_at"} {
		update := initial
		update.Name = "tampered"
		if field == "request_key" {
			update.RequestKey = "idempotency"
		} else {
			update.ExpectedUpdatedAt = "2026-11-29T00:00:00Z"
		}
		if _, err := s.UpdateCampaign(ctx, initial.ID, update, "actor"); !errors.Is(err, ErrAtomicAuditRequired) {
			t.Fatalf("%s: %v", field, err)
		}
	}
	campaigns, err := s.ListCampaigns(ctx, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(campaigns) != 1 || campaigns[0].Name != created.Name || campaigns[0].Enabled != created.Enabled {
		t.Fatalf("rejected updates changed state: %+v", campaigns)
	}
}
