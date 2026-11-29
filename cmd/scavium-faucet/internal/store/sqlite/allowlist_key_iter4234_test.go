package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAllowlist4234DurableReplayConflictAndRollback(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	_, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "allow4234", Name: "Allow", Scope: domain.CampaignScopeAllowlist}, "operator")
	if err != nil {
		t.Fatal(err)
	}
	addr := common.HexToAddress("0x0000000000000000000000000000000000004234")
	entry := domain.CampaignAllowlistEntry{CampaignID: "allow4234", Address: addr, Note: "first"}
	call := func(key string, e domain.CampaignAllowlistEntry) error {
		return s.AddCampaignAllowlistEntryWithAuditKey(ctx, e, "operator", key)
	}
	if err := call("key4234", entry); err != nil {
		t.Fatal(err)
	}
	if err := call("key4234", entry); err != nil {
		t.Fatal(err)
	}
	changed := entry
	changed.Note = "different"
	if err := call("key4234", changed); !errors.Is(err, ErrAllowlistRequestKeyConflict) {
		t.Fatalf("payload collision %v", err)
	}
	var n int
	for _, q := range []string{`SELECT COUNT(*) FROM admin_allowlist_request_results WHERE request_key='key4234'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_allowlist_add' AND target='allow4234'`} {
		if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 1 {
			t.Fatalf("count %d err %v query %s", n, err, q)
		}
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER fail_allow4234 BEFORE INSERT ON admin_allowlist_request_results BEGIN SELECT RAISE(ABORT,'ledger unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	other := entry
	other.Address = common.HexToAddress("0x0000000000000000000000000000000000004235")
	if err := call("key4235", other); err == nil {
		t.Fatal("expected atomic rollback")
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_allowlist WHERE campaign_id=? AND address=?`, other.CampaignID, other.Address.Hex()).Scan(&n); err != nil || n != 0 {
		t.Fatalf("rollback count %d %v", n, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER fail_allow4234`); err != nil {
		t.Fatal(err)
	}
	if err := call("key4235", other); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM campaign_allowlist WHERE campaign_id=? AND address=?`, entry.CampaignID, entry.Address.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := call("key4234", entry); !errors.Is(err, ErrAllowlistReplayStateConflict) {
		t.Fatalf("stale replay %v", err)
	}
}
