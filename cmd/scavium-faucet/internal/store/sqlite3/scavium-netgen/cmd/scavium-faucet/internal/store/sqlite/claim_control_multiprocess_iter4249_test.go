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

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestClaimControl4249ConcurrentFirstWritesAcrossProcesses(t *testing.T) {
	if os.Getenv("SCAVIUM_4249_CHILD") == "1" {
		s, err := Open(os.Getenv("SCAVIUM_4249_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		for i := 0; i < 35; i++ {
			err = s.AdminClaimControlWithAuditKey(context.Background(), true, "claim4249", "operator", "key4249")
			if err == nil {
				return
			}
			lower := strings.ToLower(err.Error())
			if !strings.Contains(lower, "locked") && !strings.Contains(lower, "busy") {
				t.Fatal(err)
			}
			time.Sleep(time.Duration(i+1) * 20 * time.Millisecond)
		}
		t.Fatal("sqlite busy retry exhausted")
	}
	path := filepath.Join(t.TempDir(), "claim.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	claim := testClaim("claim4249")
	claim.Status = domain.ClaimStatusFailed
	if _, err = s.CreateClaim(context.Background(), claim); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make([]error, 3)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestClaimControl4249ConcurrentFirstWritesAcrossProcesses$", "-test.count=1")
			cmd.Env = append(os.Environ(), "SCAVIUM_4249_CHILD=1", "SCAVIUM_4249_DB="+path)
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
	for _, q := range []string{`SELECT COUNT(*) FROM admin_claim_control_results WHERE request_key='key4249'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='retry_claim' AND target='claim4249'`} {
		var n int
		if err = s.db.QueryRowContext(context.Background(), q).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
}
