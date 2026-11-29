package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

func TestAllowlist4466DirectKeyValidationNoAliasOrSideEffects(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "allow4466", Name: "Allow", Scope: domain.CampaignScopeAllowlist}, "operator"); err != nil {
		t.Fatal(err)
	}
	entry := domain.CampaignAllowlistEntry{CampaignID: "allow4466", Address: common.HexToAddress("0x0000000000000000000000000000000000004466"), Note: "test"}
	for _, key := range []string{"", " valid4466", "valid4466 ", "valid,4466", "valid\n4466", "valid\t4466", "valid\x7f4466", strings.Repeat("a", 129)} {
		if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", key); err == nil {
			t.Fatalf("accepted invalid key %q", key)
		}
	}
	for _, query := range []string{`SELECT COUNT(*) FROM campaign_allowlist WHERE campaign_id='allow4466'`, `SELECT COUNT(*) FROM admin_allowlist_request_results WHERE campaign_id='allow4466'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_allowlist_add' AND target='allow4466'`} {
		var n int
		if err := s.db.QueryRowContext(ctx, query).Scan(&n); err != nil || n != 0 {
			t.Fatalf("side effect %d: %v", n, err)
		}
	}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "valid4466"); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "valid4466"); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{`SELECT COUNT(*) FROM campaign_allowlist WHERE campaign_id='allow4466'`, `SELECT COUNT(*) FROM admin_allowlist_request_results WHERE campaign_id='allow4466'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_allowlist_add' AND target='allow4466'`} {
		var n int
		if err := s.db.QueryRowContext(ctx, query).Scan(&n); err != nil || n != 1 {
			t.Fatalf("replay count %d: %v", n, err)
		}
	}
}
