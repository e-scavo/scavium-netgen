package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Deliberately exposes only legacy write interfaces, hiding SQLite's atomic methods.
type legacyCampaignPolicyIter4021 struct {
	ReadStore
	CampaignStore
	campaignUpdateStore
	RuntimePolicyStore
	AuditStore
}

func TestAdmin4021CampaignPolicyRejectsSplitAudit(t *testing.T) {
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "legacy.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	legacy := NewSQLiteReadAdminService(legacyCampaignPolicyIter4021{ReadStore: db, CampaignStore: db, campaignUpdateStore: db, RuntimePolicyStore: db, AuditStore: db})
	atomic := NewSQLiteReadAdminService(db)
	req := CampaignRequest{ID: "camp4021", Name: "Campaign", Scope: string(domain.CampaignScopePublic), Enabled: true}
	if _, err := legacy.CreateCampaign(ctx, req, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("legacy create: %v", err)
	}
	if _, err := db.GetCampaign(ctx, req.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("legacy create mutated: %v", err)
	}
	if _, err := atomic.CreateCampaign(ctx, req, "operator"); err != nil {
		t.Fatalf("atomic create: %v", err)
	}
	req.Name = "Changed"
	if _, err := legacy.UpdateCampaign(ctx, req.ID, req, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("legacy update: %v", err)
	}
	if err := legacy.DisableCampaign(ctx, req.ID, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("legacy disable: %v", err)
	}
	got, err := db.GetCampaign(ctx, req.ID)
	if err != nil || got.Name != "Campaign" || !got.Enabled {
		t.Fatalf("campaign changed: %+v %v", got, err)
	}
	if _, err := legacy.SetRuntimePolicy(ctx, SetRuntimePolicyRequest{CooldownSeconds: 100}, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("legacy policy set: %v", err)
	}
	policy, err := db.GetRuntimePolicy(ctx)
	if err != nil || policy.CooldownSeconds != 0 {
		t.Fatalf("policy changed: %+v %v", policy, err)
	}
	if _, err := atomic.SetRuntimePolicy(ctx, SetRuntimePolicyRequest{CooldownSeconds: 100}, "operator"); err != nil {
		t.Fatalf("atomic policy set: %v", err)
	}
	if err := legacy.ClearRuntimePolicy(ctx, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("legacy policy clear: %v", err)
	}
	policy, err = db.GetRuntimePolicy(ctx)
	if err != nil || policy.CooldownSeconds != 100 {
		t.Fatalf("policy cleared: %+v %v", policy, err)
	}
	if _, err := legacy.CreateInvitationCode(ctx, InvitationCodeRequest{Code: "INV4021", CampaignID: req.ID, Enabled: true, MaxUses: 1}, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("legacy invitation: %v", err)
	}
	if _, err := db.GetInvitationCode(ctx, "INV4021"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("invitation created: %v", err)
	}
	if err := legacy.AddAllowlistEntry(ctx, AllowlistAddRequest{CampaignID: req.ID, Address: "0x1111111111111111111111111111111111111111"}, "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("legacy allowlist: %v", err)
	}
}
