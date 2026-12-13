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

func TestTokenDisable4188ConcurrentFirstWritesAcrossProcesses(t *testing.T) {
	if os.Getenv("SCAVIUM_4188_CHILD") == "1" {
		s, err := Open(os.Getenv("SCAVIUM_4188_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		for i := 0; i < 15; i++ {
			err = s.DisableTokenWithAuditKey(context.Background(), "token4188", "admin", "request4188")
			if err == nil {
				return
			}
			if !strings.Contains(strings.ToLower(err.Error()), "locked") && !strings.Contains(strings.ToLower(err.Error()), "busy") {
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
	_, err = s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('token4188','TOK','Token','native','',18,'1','0',1,'','admin','',?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO campaigns (id,name,token_id,scope,enabled,created_at,updated_at) VALUES ('campaign4188','Campaign','token4188','public',1,?,?)`, now, now)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make([]error, 3)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestTokenDisable4188ConcurrentFirstWritesAcrossProcesses$", "-test.count=1")
			cmd.Env = append(os.Environ(), "SCAVIUM_4188_CHILD=1", "SCAVIUM_4188_DB="+path)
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
	for _, q := range []string{`SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='request4188'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='token4188' AND action='token_disable'`} {
		var n int
		if err = s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
	for _, q := range []string{`SELECT enabled FROM faucet_tokens WHERE id='token4188'`, `SELECT enabled FROM campaigns WHERE id='campaign4188'`} {
		var n int
		if err = s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
}
