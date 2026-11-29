package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAdminList4240ReplayRejectsIdenticalReplacement(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	if err := s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, "203.0.113.91", "same", "operator", "original4240"); err != nil {
		t.Fatal(err)
	}
	// A different request can replace the same value with identical content.
	if err := s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, "203.0.113.91", "same", "operator", "replacement4240"); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, "203.0.113.91", "same", "operator", "original4240"); !errors.Is(err, ErrBlocklistReplayStateConflict) {
		t.Fatalf("stale blocklist replay: %v", err)
	}
	_, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "generation4240", Name: "Generation", Scope: domain.CampaignScopeAllowlist}, "operator")
	if err != nil {
		t.Fatal(err)
	}
	entry := domain.CampaignAllowlistEntry{CampaignID: "generation4240", Address: common.HexToAddress("0x0000000000000000000000000000000000004240"), Note: "same"}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "allowOriginal4240"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM campaign_allowlist WHERE campaign_id=? AND address=?`, entry.CampaignID, entry.Address.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "allowReplacement4240"); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "allowOriginal4240"); !errors.Is(err, ErrAllowlistReplayStateConflict) {
		t.Fatalf("stale allowlist replay: %v", err)
	}
}

// A receipt created before the generation migration must never be treated as
// proof that a later identical row is the result of that old request.
func TestAdminList4241LegacyReceiptFailsClosed(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	if err := s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, "203.0.113.92", "same", "operator", "legacy4241"); err != nil {
		t.Fatal(err)
	}
	// The immutable trigger deliberately prevents tampering. Simulate a receipt
	// imported from a pre-049 database through a legacy insert (empty generation).
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_blocklist_request_results(actor,request_key,request_hash,operation,key_type,key_value,result_reason,created_at,state_generation)
 SELECT actor,'legacyCopy4241',request_hash,operation,key_type,key_value,result_reason,created_at,'' FROM admin_blocklist_request_results WHERE request_key='legacy4241'`); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, "203.0.113.92", "same", "operator", "legacyCopy4241"); !errors.Is(err, ErrBlocklistReplayStateConflict) {
		t.Fatalf("legacy blocklist receipt replay: %v", err)
	}
	_, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "legacy4241", Name: "Legacy", Scope: domain.CampaignScopeAllowlist}, "operator")
	if err != nil {
		t.Fatal(err)
	}
	entry := domain.CampaignAllowlistEntry{CampaignID: "legacy4241", Address: common.HexToAddress("0x0000000000000000000000000000000000004241"), Note: "same"}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "legacyAllow4241"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_allowlist_request_results(actor,request_key,request_hash,campaign_id,address,note,created_at,state_generation)
 SELECT actor,'legacyAllowCopy4241',request_hash,campaign_id,address,note,created_at,'' FROM admin_allowlist_request_results WHERE request_key='legacyAllow4241'`); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "legacyAllowCopy4241"); !errors.Is(err, ErrAllowlistReplayStateConflict) {
		t.Fatalf("legacy allowlist receipt replay: %v", err)
	}
}
