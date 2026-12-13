package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAdminReplay5912AuditedReceiptsSurviveReopenAndRejectAuditDrift(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "admin5912.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, "2001:db8::5912", "risk", "admin", "block5912"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "allow5912", Name: "Allow", Scope: domain.CampaignScopeAllowlist}, "admin"); err != nil {
		t.Fatal(err)
	}
	entry := domain.CampaignAllowlistEntry{CampaignID: "allow5912", Address: common.HexToAddress("0x0000000000000000000000000000000000005912"), Note: "trust"}
	if err = s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "admin", "allow5912key"); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	block := func() error {
		return s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, "2001:0db8:0:0:0:0:0:5912", "risk", "admin", "block5912")
	}
	allow := func() error { return s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "admin", "allow5912key") }
	if err = block(); err != nil {
		t.Fatalf("valid block receipt after reopen: %v", err)
	}
	if err = allow(); err != nil {
		t.Fatalf("valid allow receipt after reopen: %v", err)
	}
	for _, tc := range []struct {
		name, action, target string
		replay               func() error
	}{
		{"blocklist", "blocklist_add", "blocklist", block},
		{"allowlist", "campaign_allowlist_add", "allow5912", allow},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Simulate out-of-band audit corruption while the immutable receipt and
			// the materialized state remain unchanged. This must not become success.
			if _, err := s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET detail='corrupt5912' WHERE action=? AND target=?`, tc.action, tc.target); err != nil {
				t.Fatal(err)
			}
			if err := tc.replay(); !errors.Is(err, ErrBlocklistReplayStateConflict) && !errors.Is(err, ErrAllowlistReplayStateConflict) {
				t.Fatalf("corrupted audit replay: %v", err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE admin_audit_logs SET detail=? WHERE action=? AND target=?`, func() string {
				if tc.action == "blocklist_add" {
					return "ip"
				}
				return ""
			}(), tc.action, tc.target); err != nil {
				t.Fatal(err)
			}
			if err := tc.replay(); err != nil {
				t.Fatalf("repaired receipt must replay: %v", err)
			}
		})
	}
	for _, q := range []string{
		`SELECT COUNT(*) FROM admin_blocklist_request_results WHERE request_key='block5912'`,
		`SELECT COUNT(*) FROM admin_allowlist_request_results WHERE request_key='allow5912key'`,
		`SELECT COUNT(*) FROM admin_audit_logs WHERE action='blocklist_add'`,
		`SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_allowlist_add'`,
	} {
		var n int
		if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 1 {
			t.Fatalf("duplicate or missing durable evidence: %q count=%d err=%v", q, n, err)
		}
	}
}
