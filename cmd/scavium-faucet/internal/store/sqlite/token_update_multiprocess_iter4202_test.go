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
)

func TestTokenUpdate4202ConcurrentFirstWritesAcrossProcesses(t *testing.T) {
	const id = "token4202"
	if os.Getenv("SCAVIUM_4202_CHILD") == "1" {
		s, err := Open(os.Getenv("SCAVIUM_4202_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		for i := 0; i < 20; i++ {
			token, e := s.GetFaucetToken(context.Background(), id)
			if e != nil {
				t.Fatal(e)
			}
			token.Name = "Updated concurrently"
			_, err = s.UpdateFaucetTokenWithAuditKey(context.Background(), token, "operator", "key4202")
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
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	_, err = s.db.ExecContext(ctx, `INSERT INTO faucet_tokens(id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES('token4202','TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make([]error, 3)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestTokenUpdate4202ConcurrentFirstWritesAcrossProcesses$", "-test.count=1")
			cmd.Env = append(os.Environ(), "SCAVIUM_4202_CHILD=1", "SCAVIUM_4202_DB="+path)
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
	for _, q := range []string{`SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='key4202'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='token4202' AND action='token_update'`} {
		var n int
		if err = s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
	token, err := s.GetFaucetToken(ctx, id)
	if err != nil || token.Name != "Updated concurrently" {
		t.Fatalf("token: %v %v", token.Name, err)
	}
}
