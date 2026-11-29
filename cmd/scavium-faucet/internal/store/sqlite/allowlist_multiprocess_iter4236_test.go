package sqlite

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAllowlist4236ConcurrentFirstWritesAcrossProcesses(t *testing.T) {
	ctx := context.Background()
	path := os.Getenv("SCAVIUM_4236_DB")
	addr := common.HexToAddress("0x0000000000000000000000000000000000004236")
	if os.Getenv("SCAVIUM_4236_CHILD") == "1" {
		s, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		entry := domain.CampaignAllowlistEntry{CampaignID: "allow4236", Address: addr, Note: "multiprocess"}
		for i := 0; i < 35; i++ {
			err = s.AddCampaignAllowlistEntryWithAuditKey(ctx, entry, "operator", "key4236")
			if err == nil {
				return
			}
			low := strings.ToLower(err.Error())
			if !strings.Contains(low, "locked") && !strings.Contains(low, "busy") {
				t.Fatal(err)
			}
			time.Sleep(time.Duration(i+1) * 20 * time.Millisecond)
		}
		t.Fatal("sqlite busy retry exhausted")
	}
	path = filepath.Join(t.TempDir(), "allowlist4236.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "allow4236", Name: "Allow", Scope: domain.CampaignScopeAllowlist}, "operator"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make([]error, 3)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestAllowlist4236ConcurrentFirstWritesAcrossProcesses$", "-test.count=1")
			cmd.Env = append(os.Environ(), "SCAVIUM_4236_CHILD=1", "SCAVIUM_4236_DB="+path)
			out, e := cmd.CombinedOutput()
			if e != nil {
				errs[i] = fmt.Errorf("child %d: %w: %s", i, e, out)
			}
		}(i)
	}
	wg.Wait()
	for _, e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, q := range []string{`SELECT COUNT(*) FROM campaign_allowlist WHERE campaign_id='allow4236'`, `SELECT COUNT(*) FROM admin_allowlist_request_results WHERE request_key='key4236'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_allowlist_add' AND target='allow4236'`} {
		var n int
		if err = s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
}
