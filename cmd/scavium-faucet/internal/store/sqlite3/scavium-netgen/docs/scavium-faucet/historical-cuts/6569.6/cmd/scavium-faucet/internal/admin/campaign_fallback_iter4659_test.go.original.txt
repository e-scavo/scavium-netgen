package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// A reader with durable campaigns but no update capability must never
// acknowledge an in-memory update that durable reads cannot observe.
type campaignReaderOnly4659 struct {
	ReadStore
	CampaignStore
}

func TestAdmin4659CampaignReaderWithoutWriterFailsClosed(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "fallback.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	created, err := db.CreateCampaign(ctx, domain.Campaign{ID: "camp4659", Name: "Original", Scope: domain.CampaignScopePublic})
	if err != nil {
		t.Fatal(err)
	}
	svc := NewSQLiteReadAdminService(campaignReaderOnly4659{ReadStore: db, CampaignStore: db})
	req := CampaignRequest{ID: created.ID, Name: "Changed", Scope: string(domain.CampaignScopePublic)}
	if _, err := svc.UpdateCampaign(ctx, created.ID, req, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("expected fail closed, got %v", err)
	}
	got, err := svc.ListCampaigns(ctx, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "Original" {
		t.Fatalf("persistent reader diverged: %+v", got)
	}
	if _, err := svc.UpdateCampaign(ctx, created.ID, req, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("second attempt: %v", err)
	}
	// Iter4660: keyed mutations must also reject the incomplete adapter.
	if _, err := svc.UpdateCampaignKey4402(ctx, created.ID, req, "operator", "key4660"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("keyed update bypassed missing writer: %v", err)
	}
	if persisted, err := db.GetCampaign(ctx, created.ID); err != nil || persisted.Name != "Original" {
		t.Fatalf("durable state changed after keyed rejection: %+v %v", persisted, err)
	}
}
