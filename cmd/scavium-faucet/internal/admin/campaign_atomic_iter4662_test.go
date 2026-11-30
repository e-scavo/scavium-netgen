package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// A legacy adapter exposes persistent CRUD but deliberately hides the
// transaction-capable audit writers. No mutation may leak through it.
type campaignLegacy4662 struct {
	ReadStore
	CampaignStore
	campaignUpdateStore
}

func TestAdmin4662PersistentCampaignMutationsRequireAtomicAudit(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "legacy.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	initial, err := db.CreateCampaign(ctx, domain.Campaign{ID: "legacy4662", Name: "Before", Scope: domain.CampaignScopePublic, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	svc := NewSQLiteReadAdminService(campaignLegacy4662{ReadStore: db, CampaignStore: db, campaignUpdateStore: db})
	req := CampaignRequest{ID: "new4662", Name: "New", Scope: string(domain.CampaignScopePublic)}
	if _, err = svc.CreateCampaign(ctx, req, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("create: %v", err)
	}
	if _, err = db.GetCampaign(ctx, req.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("create persisted: %v", err)
	}
	change := CampaignRequest{ID: initial.ID, Name: "After", Scope: string(domain.CampaignScopePublic), Enabled: true}
	if _, err = svc.UpdateCampaign(ctx, initial.ID, change, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("update: %v", err)
	}
	if err = svc.DisableCampaign(ctx, initial.ID, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("disable: %v", err)
	}
	current, err := db.GetCampaign(ctx, initial.ID)
	if err != nil || current.Name != "Before" || !current.Enabled {
		t.Fatalf("state changed: %+v %v", current, err)
	}
}
