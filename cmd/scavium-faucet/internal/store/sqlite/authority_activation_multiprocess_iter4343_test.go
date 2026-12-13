package sqlite

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// TestAuthority4343 exercises the durable activation receipt with independent
// OS processes and database connections, not merely concurrent goroutines.
func TestAuthority4343KeyedTokenAcrossProcesses(t *testing.T) {
	const key = "activation-multiprocess-4343"
	if os.Getenv("SCAVIUM_4343_CHILD") == "1" {
		s, err := Open(os.Getenv("SCAVIUM_4343_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		rpc := activationRPC{owner: common.HexToAddress(os.Getenv("SCAVIUM_4343_OWNER")), chainID: 31337}
		for i := 0; i < 35; i++ {
			err = s.RevalidateAndEnableTokenKey4330(context.Background(), os.Getenv("SCAVIUM_4343_TOKEN"), os.Getenv("SCAVIUM_4343_ACTOR"), rpc, 31337, 2, common.Hash{}, key)
			if err == nil || (os.Getenv("SCAVIUM_4343_CONFLICT") == "1" && errors.Is(err, ErrVerifiedActivationKeyConflict4330)) {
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
	path := filepath.Join(t.TempDir(), "activation.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id, _, owner := setupActivationToken(t, s)
	var wg sync.WaitGroup
	errs := make([]error, 3)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestAuthority4343KeyedTokenAcrossProcesses$", "-test.count=1")
			cmd.Env = append(os.Environ(), "SCAVIUM_4343_CHILD=1", "SCAVIUM_4343_DB="+path, "SCAVIUM_4343_TOKEN="+id, "SCAVIUM_4343_OWNER="+owner.Hex(), "SCAVIUM_4343_ACTOR=operator")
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
	for _, q := range []string{`SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='token' AND request_key='activation-multiprocess-4343'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_enable_authority_revalidated' AND target=?`} {
		var n int
		var e error
		if strings.Contains(q, "target=?") {
			e = s.db.QueryRowContext(context.Background(), q, id).Scan(&n)
		} else {
			e = s.db.QueryRowContext(context.Background(), q).Scan(&n)
		}
		if e != nil || n != 1 {
			t.Fatalf("%s: %d %v", q, n, e)
		}
	}
}

// TestAuthority4344 confirms a different process cannot reuse a committed key
// with a different actor, while preserving the original receipt and audit.
func TestAuthority4344CrossProcessActorConflict(t *testing.T) {
	path := filepath.Join(t.TempDir(), "activation-conflict.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableTokenKey4330(context.Background(), id, "operator", rpc, 31337, 2, common.Hash{}, "activation-multiprocess-4343"); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestAuthority4343KeyedTokenAcrossProcesses$", "-test.count=1")
	cmd.Env = append(os.Environ(), "SCAVIUM_4343_CHILD=1", "SCAVIUM_4343_CONFLICT=1", "SCAVIUM_4343_DB="+path, "SCAVIUM_4343_TOKEN="+id, "SCAVIUM_4343_OWNER="+owner.Hex(), "SCAVIUM_4343_ACTOR=intruder")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("cross-process conflict: %v: %s", err, out)
	}
	var n int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='token' AND request_key='activation-multiprocess-4343' AND actor='operator'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("original receipt: %d %v", n, err)
	}
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_enable_authority_revalidated' AND target=?`, id).Scan(&n); err != nil || n != 1 {
		t.Fatalf("original audit: %d %v", n, err)
	}
}
