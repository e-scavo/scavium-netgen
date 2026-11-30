package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAllowlist4613RollbackPreservesAuditedEntry(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := domain.Campaign{ID: "campaign4613", Name: "Test", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err := s.CreateCampaignWithAudit(ctx, c, "operator"); err != nil {
		t.Fatal(err)
	}
	addr := common.HexToAddress("0x0000000000000000000000000000000000004613")
	if err := s.AddCampaignAllowlistEntryWithAudit(ctx, domain.CampaignAllowlistEntry{CampaignID: c.ID, Address: addr}, "operator"); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveCampaignAllowlistEntry(ctx, c.ID, addr); !errors.Is(err, ErrNotFound) {
		t.Fatalf("audited entry deleted: %v", err)
	}
	ok, err := s.IsAddressAllowlisted(ctx, c.ID, addr)
	if err != nil || !ok {
		t.Fatalf("audited entry missing: %v %v", ok, err)
	}
}

func TestAllowlist4614RollbackPreservesKeyedReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := domain.Campaign{ID: "campaign4614", Name: "Test", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err := s.CreateCampaignWithAudit(ctx, c, "operator"); err != nil {
		t.Fatal(err)
	}
	addr := common.HexToAddress("0x0000000000000000000000000000000000004614")
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, domain.CampaignAllowlistEntry{CampaignID: c.ID, Address: addr}, "operator", "key4614"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`DELETE FROM admin_audit_logs WHERE action='campaign_allowlist_add' AND target=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveCampaignAllowlistEntry(ctx, c.ID, addr); !errors.Is(err, ErrNotFound) {
		t.Fatalf("keyed entry deleted: %v", err)
	}
	ok, err := s.IsAddressAllowlisted(ctx, c.ID, addr)
	if err != nil || !ok {
		t.Fatalf("keyed entry missing: %v %v", ok, err)
	}
}
