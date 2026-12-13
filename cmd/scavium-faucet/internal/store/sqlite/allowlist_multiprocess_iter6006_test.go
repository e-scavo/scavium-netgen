package sqlite

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAllowlist6006ConcurrentFirstReceiptAcrossProcesses(t *testing.T) {
	ctx := context.Background()
	entry := domain.CampaignAllowlistEntry{CampaignID: "campaign6006", Address: common.HexToAddress("0x0000000000000000000000000000000000006006"), Note: "same"}
	if os.Getenv("SCAVIUM_6006_CHILD") == "1" {
		s, err := Open(os.Getenv("SCAVIUM_6006_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		if err := retryBusyLifecycle5963(ctx, func() error { return s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "key6006") }); err != nil {
			t.Fatal(err)
		}
		return
	}
	path := filepath.Join(t.TempDir(), "multiprocess6006.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: entry.CampaignID, Name: "MP", Scope: domain.CampaignScopeAllowlist}, "admin"); err != nil {
		t.Fatal(err)
	}
	const processes = 3
	errs := make([]error, processes)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestAllowlist6006ConcurrentFirstReceiptAcrossProcesses$", "-test.count=1")
			cmd.Env = append(os.Environ(), "SCAVIUM_6006_CHILD=1", "SCAVIUM_6006_DB="+path)
			if output, err := cmd.CombinedOutput(); err != nil {
				errs[i] = fmt.Errorf("child %d: %w: %s", i, err, output)
			}
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_allowlist_request_results WHERE actor='operator' AND request_key='key6006' AND receipt_kind='insert'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("insert receipts=%d err=%v", count, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_allowlist_add' AND target=?`, entry.CampaignID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("insert audits=%d err=%v", count, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_allowlist WHERE campaign_id=? AND address=?`, entry.CampaignID, entry.Address.Hex()).Scan(&count); err != nil || count != 1 {
		t.Fatalf("entries=%d err=%v", count, err)
	}
	if err := s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "other", "key6006noop"); err != nil {
		t.Fatal(err)
	}
	var kind string
	if err := s.db.QueryRowContext(ctx, `SELECT receipt_kind FROM admin_allowlist_request_results WHERE actor='other' AND request_key='key6006noop'`).Scan(&kind); err != nil || kind != "noop" {
		t.Fatalf("no-op marker=%q err=%v", kind, err)
	}
}

func TestAllowlist6007ReceiptFailureRollsBackOriginAndAudit(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign6007", Name: "RB", Scope: domain.CampaignScopeAllowlist}, "admin"); err != nil {
		t.Fatal(err)
	}
	entry := domain.CampaignAllowlistEntry{CampaignID: "campaign6007", Address: common.HexToAddress("0x0000000000000000000000000000000000006007"), Note: "rollback"}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER fail_allowlist6007 BEFORE INSERT ON admin_allowlist_request_results BEGIN SELECT RAISE(ABORT,'receipt unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	call := func() error { return s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "key6007") }
	if err := call(); err == nil {
		t.Fatal("expected receipt write failure")
	}
	for _, q := range []string{`SELECT COUNT(*) FROM campaign_allowlist WHERE campaign_id='campaign6007'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_allowlist_add' AND target='campaign6007'`, `SELECT COUNT(*) FROM admin_allowlist_request_results WHERE request_key='key6007'`} {
		var n int
		if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 0 {
			t.Fatalf("rollback %q: count=%d err=%v", q, n, err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER fail_allowlist6007`); err != nil {
		t.Fatal(err)
	}
	if err := call(); err != nil {
		t.Fatal(err)
	}
	if err := call(); err != nil {
		t.Fatalf("replay after rollback: %v", err)
	}
}
