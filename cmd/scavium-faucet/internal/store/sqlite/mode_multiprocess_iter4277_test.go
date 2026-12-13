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

func TestMode4277ConcurrentReplayAcrossProcesses(t *testing.T) {
	const key = "mode4277-shared"
	ctx := context.Background()
	if os.Getenv("SCAVIUM_4277_CHILD") == "1" {
		s, err := Open(os.Getenv("SCAVIUM_4277_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		entry := domain.AdminAuditEntry{Action: "set_mode", Actor: "operator", Target: "faucet", Detail: "paused", CreatedAt: "2026-11-28T12:00:00Z"}
		for i := 0; i < 35; i++ {
			version, e := s.LatestAuditedFaucetModeVersion(ctx)
			if e == nil {
				var status string
				status, e = s.AppendFaucetModeWithRequestKey(ctx, version, entry, key)
				if e == nil && (status == "committed" || status == "replay") {
					return
				}
				if e == nil {
					t.Fatalf("unexpected status %q", status)
				}
			}
			if e == nil || (!strings.Contains(strings.ToLower(e.Error()), "locked") && !strings.Contains(strings.ToLower(e.Error()), "busy")) {
				t.Fatal(e)
			}
			time.Sleep(time.Duration(i+1) * 20 * time.Millisecond)
		}
		t.Fatal("sqlite busy retry exhausted")
	}
	path := filepath.Join(t.TempDir(), "mode.db")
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
			cmd := exec.Command(os.Args[0], "-test.run=^TestMode4277ConcurrentReplayAcrossProcesses$", "-test.count=1")
			cmd.Env = append(os.Environ(), "SCAVIUM_4277_CHILD=1", "SCAVIUM_4277_DB="+path)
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
	for _, q := range []string{`SELECT COUNT(*) FROM admin_mode_request_results WHERE request_key='mode4277-shared'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='set_mode' AND target='faucet'`} {
		var n int
		if e := s.db.QueryRowContext(ctx, q).Scan(&n); e != nil || n != 1 {
			t.Fatalf("query %q count %d error %v", q, n, e)
		}
	}
	mode, found, e := s.LatestAuditedFaucetMode(ctx)
	if e != nil || !found || mode != "paused" {
		t.Fatalf("mode=%q found=%v err=%v", mode, found, e)
	}
}

// TestMode4278 verifies a reused key cannot commit two different mode values
// even when separate Go processes race to become the first writer.
func TestMode4278ConflictingModesAcrossProcesses(t *testing.T) {
	ctx := context.Background()
	if os.Getenv("SCAVIUM_4278_CHILD") == "1" {
		s, e := Open(os.Getenv("SCAVIUM_4278_DB"))
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		mode := os.Getenv("SCAVIUM_4278_MODE")
		entry := domain.AdminAuditEntry{Action: "set_mode", Actor: "operator", Target: "faucet", Detail: mode, CreatedAt: "2026-11-28T12:00:00Z"}
		for i := 0; i < 35; i++ {
			version, err := s.LatestAuditedFaucetModeVersion(ctx)
			if err == nil {
				var status string
				status, err = s.AppendFaucetModeWithRequestKey(ctx, version, entry, "mode4278-shared")
				if err == nil {
					if status == "committed" || status == "replay" || status == "conflict" {
						return
					}
					t.Fatalf("unexpected status %q", status)
				}
			}
			if err == nil || (!strings.Contains(strings.ToLower(err.Error()), "locked") && !strings.Contains(strings.ToLower(err.Error()), "busy")) {
				t.Fatal(err)
			}
			time.Sleep(time.Duration(i+1) * 20 * time.Millisecond)
		}
		t.Fatal("sqlite busy retry exhausted")
	}
	path := filepath.Join(t.TempDir(), "mode.db")
	s, e := openFreshDurableTestStore6569_6(t, path)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	modes := []string{"active", "paused", "maintenance"}
	var wg sync.WaitGroup
	errs := make([]error, len(modes))
	for i, mode := range modes {
		wg.Add(1)
		go func(i int, mode string) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestMode4278ConflictingModesAcrossProcesses$", "-test.count=1")
			cmd.Env = append(os.Environ(), "SCAVIUM_4278_CHILD=1", "SCAVIUM_4278_DB="+path, "SCAVIUM_4278_MODE="+mode)
			out, err := cmd.CombinedOutput()
			if err != nil {
				errs[i] = fmt.Errorf("child %d: %w: %s", i, err, out)
			}
		}(i, mode)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, q := range []string{`SELECT COUNT(*) FROM admin_mode_request_results WHERE request_key='mode4278-shared'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='set_mode' AND target='faucet'`} {
		var n int
		if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 1 {
			t.Fatalf("query %q count %d err %v", q, n, err)
		}
	}
	var saved string
	if err := s.db.QueryRowContext(ctx, `SELECT requested_mode FROM admin_mode_request_results WHERE request_key='mode4278-shared'`).Scan(&saved); err != nil {
		t.Fatal(err)
	}
	latest, found, err := s.LatestAuditedFaucetMode(ctx)
	if err != nil || !found || latest != saved {
		t.Fatalf("latest=%q saved=%q found=%v err=%v", latest, saved, found, err)
	}
}
