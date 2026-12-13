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

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestPolicy4264ConcurrentKeyedWritesAcrossProcesses(t *testing.T) {
	const key = "policy4264"
	ctx := context.Background()
	summary := func(domain.RuntimePolicy) string { return "changed" }
	if os.Getenv("SCAVIUM_4264_CHILD") == "1" {
		s, err := Open(os.Getenv("SCAVIUM_4264_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		for i := 0; i < 35; i++ {
			err = s.AdminRuntimePolicyWithAuditKey(ctx, false, domain.RuntimePolicy{CooldownSeconds: 42}, "operator", key, summary)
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
	path := filepath.Join(t.TempDir(), "policy.db")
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
			cmd := exec.Command(os.Args[0], "-test.run=^TestPolicy4264ConcurrentKeyedWritesAcrossProcesses$", "-test.count=1")
			cmd.Env = append(os.Environ(), "SCAVIUM_4264_CHILD=1", "SCAVIUM_4264_DB="+path)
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
		`SELECT COUNT(*) FROM admin_runtime_policy_request_results WHERE request_key='policy4264'`,
		`SELECT COUNT(*) FROM admin_audit_logs WHERE action='set_runtime_policy'`,
	} {
		var n int
		if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
	got, err := s.GetRuntimePolicy(ctx)
	if err != nil || got.CooldownSeconds != 42 {
		t.Fatalf("policy %+v %v", got, err)
	}
}

func TestPolicy4265ConflictingPayloadsAcrossProcesses(t *testing.T) {
	const key = "policy4265"
	ctx := context.Background()
	summary := func(domain.RuntimePolicy) string { return "changed" }
	if os.Getenv("SCAVIUM_4265_CHILD") == "1" {
		s, err := Open(os.Getenv("SCAVIUM_4265_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		value := 42
		if os.Getenv("SCAVIUM_4265_VALUE") == "43" {
			value = 43
		}
		for i := 0; i < 35; i++ {
			err = s.AdminRuntimePolicyWithAuditKey(ctx, false, domain.RuntimePolicy{CooldownSeconds: value}, "operator", key, summary)
			if err == nil || errors.Is(err, ErrAdminPolicyRequestKeyConflict) {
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
	path := filepath.Join(t.TempDir(), "policy.db")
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
			value := "42"
			if i == 1 {
				value = "43"
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestPolicy4265ConflictingPayloadsAcrossProcesses$", "-test.count=1")
			cmd.Env = append(os.Environ(), "SCAVIUM_4265_CHILD=1", "SCAVIUM_4265_DB="+path, "SCAVIUM_4265_VALUE="+value)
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
		`SELECT COUNT(*) FROM admin_runtime_policy_request_results WHERE request_key='policy4265'`,
		`SELECT COUNT(*) FROM admin_audit_logs WHERE action='set_runtime_policy'`,
	} {
		var n int
		if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d %v", q, n, err)
		}
	}
	got, err := s.GetRuntimePolicy(ctx)
	if err != nil || (got.CooldownSeconds != 42 && got.CooldownSeconds != 43) {
		t.Fatalf("policy %+v %v", got, err)
	}
}

func TestPolicy4266ConcurrentDistinctKeysInvalidateOlderReplay(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "policy.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	summary := func(domain.RuntimePolicy) string { return "changed" }
	p := domain.RuntimePolicy{CooldownSeconds: 42}
	if err := s.AdminRuntimePolicyWithAuditKey(ctx, false, p, "operator", "first4266", summary); err != nil {
		t.Fatal(err)
	}
	// A second independent process applies the same policy with a different key.
	cmd := exec.Command(os.Args[0], "-test.run=^TestPolicy4266Child$", "-test.count=1")
	cmd.Env = append(os.Environ(), "SCAVIUM_4266_CHILD=1", "SCAVIUM_4266_DB="+path)
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("child: %v: %s", e, out)
	}
	if err := s.AdminRuntimePolicyWithAuditKey(ctx, false, p, "operator", "first4266", summary); !errors.Is(err, ErrAdminPolicyReplayStateConflict) {
		t.Fatalf("expected stale replay conflict, got %v", err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='set_runtime_policy'`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("audit=%d %v", n, err)
	}
}

func TestPolicy4266Child(t *testing.T) {
	if os.Getenv("SCAVIUM_4266_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_4266_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.AdminRuntimePolicyWithAuditKey(context.Background(), false, domain.RuntimePolicy{CooldownSeconds: 42}, "operator", "second4266", func(domain.RuntimePolicy) string { return "changed" }); err != nil {
		t.Fatal(err)
	}
}
