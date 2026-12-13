package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestToken4210CreateConcurrentFirstWritesAcrossProcesses(t *testing.T) {
	const id = "token4210"
	token := domain.FaucetTokenCatalogEntry{ID: id, Symbol: "TST", Name: "Concurrent create", Type: domain.TokenTypeNative, Enabled: true, Source: "admin", AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(0)}
	if os.Getenv("SCAVIUM_4210_CHILD") == "1" {
		s, err := Open(os.Getenv("SCAVIUM_4210_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		for i := 0; i < 30; i++ {
			_, err = s.CreateFaucetTokenWithAuditKey(context.Background(), token, "operator", "key4210")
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
	path := filepath.Join(t.TempDir(), "token.db")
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
			cmd := exec.Command(os.Args[0], "-test.run=^TestToken4210CreateConcurrentFirstWritesAcrossProcesses$", "-test.count=1")
			cmd.Env = append(os.Environ(), "SCAVIUM_4210_CHILD=1", "SCAVIUM_4210_DB="+path)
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
	for _, q := range []string{`SELECT COUNT(*) FROM faucet_tokens WHERE id='token4210'`, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='key4210'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='token4210' AND action='token_create'`} {
		var n int
		if err = s.db.QueryRowContext(context.Background(), q).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
}
