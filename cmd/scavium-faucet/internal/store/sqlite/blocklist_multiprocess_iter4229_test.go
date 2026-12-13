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

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
)

// Three independent processes must share one durable result and one audit.
func TestBlocklist4229ConcurrentFirstWritesAcrossProcesses(t *testing.T) {
	const value = "203.0.113.229"
	if os.Getenv("SCAVIUM_4229_CHILD") == "1" {
		s, err := Open(os.Getenv("SCAVIUM_4229_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		for i := 0; i < 35; i++ {
			err = s.AdminBlocklistWithAuditKey(context.Background(), true, abuse.KeyTypeIP, value, "multiprocess", "operator", "key4229")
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
	path := filepath.Join(t.TempDir(), "blocklist.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var wg sync.WaitGroup
	errs := make([]error, 3)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestBlocklist4229ConcurrentFirstWritesAcrossProcesses$", "-test.count=1")
			cmd.Env = append(os.Environ(), "SCAVIUM_4229_CHILD=1", "SCAVIUM_4229_DB="+path)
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
	for _, q := range []string{
		`SELECT COUNT(*) FROM admin_blocklist WHERE key_type='ip' AND key_value='203.0.113.229'`,
		`SELECT COUNT(*) FROM admin_blocklist_request_results WHERE actor='operator' AND request_key='key4229'`,
		`SELECT COUNT(*) FROM admin_audit_logs WHERE action='blocklist_add' AND actor='operator'`,
	} {
		var n int
		if err = s.db.QueryRowContext(context.Background(), q).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
}
