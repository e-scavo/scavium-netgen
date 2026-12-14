package sqlite

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Iter2915: an OS process dying during a signed RPC window must leave a
// durable marker even though its kernel file lock is automatically released.
// A new process must not mistake that released file lock for RPC certainty.
func TestBroadcast2915SIGKILLChild(t *testing.T) {
	if os.Getenv("SCAVIUM_2915_CHILD") != "yes" {
		return
	}
	// Test-only injection to prove that the parent reports a child startup
	// failure immediately rather than misclassifying it as a slow RPC window.
	if os.Getenv("SCAVIUM_2915_FAIL_STARTUP_TEST") == "yes" {
		t.Fatal("injected child startup failure 6488.23.1")
	}
	ctx := context.Background()
	s, err := Open(os.Getenv("SCAVIUM_2915_DB"))
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 23)
	id := "signed-rpc-killed-2915"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 23, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err := s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("SCAVIUM_2915_READY"), []byte(hash.Hex()), 0600); err != nil {
		t.Fatal(err)
	}
	for {
		time.Sleep(time.Second)
	}
}

// waitFor2915SignedWindow separates a slow child startup from a child which
// already exited with a useful failure. The ready file is written only AFTER
// BeginSignedBroadcast has committed the durable marker.
// A timeout is a test harness failure; it must not be interpreted as a lost
// payment or as proof that the broadcast marker was absent.
func waitFor2915SignedWindow(ready string, finished <-chan error, budget time.Duration) (bool, error) {
	timer := time.NewTimer(budget)
	defer timer.Stop()
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	for {
		if _, err := os.Stat(ready); err == nil {
			// Report a child that exited just as it created the ready marker.
			select {
			case exitErr := <-finished:
				return true, fmt.Errorf("signed RPC child exited during startup: %v", exitErr)
			default:
				return false, nil
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return false, fmt.Errorf("inspect signed RPC readiness: %w", err)
		}
		select {
		case exitErr := <-finished:
			return true, fmt.Errorf("signed RPC child exited before readiness: %v", exitErr)
		case <-timer.C:
			return false, fmt.Errorf("signed RPC child did not reach readiness within %s", budget)
		case <-ticker.C:
		}
	}
}

func TestBroadcast2915SIGKILLRetainsDurableBarrierAcrossProcesses(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux SIGKILL and flock required")
	}
	path := filepath.Join(t.TempDir(), "rpc-killed.db")
	// Migrations are orthogonal to the process-death test. Start with a
	// distinct migrated durable schema, then let the child write the marker.
	if _, err := cloneDurableTestSchema6568_1(filepath.Dir(path), filepath.Base(path)); err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(t.TempDir(), "ready")
	cmd := exec.Command(os.Args[0], "-test.run=^TestBroadcast2915SIGKILLChild$")
	cmd.Env = append(os.Environ(), "SCAVIUM_2915_CHILD=yes", "SCAVIUM_2915_DB="+path, "SCAVIUM_2915_READY="+ready)
	var childOutput bytes.Buffer
	cmd.Stdout, cmd.Stderr = &childOutput, &childOutput
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// Only this goroutine calls Wait. The parent must reap the process on
	// every path, including a failed assertion or an exceeded startup budget.
	finished := make(chan error, 1)
	go func() { finished <- cmd.Wait() }()
	childReaped := false
	defer func() {
		if !childReaped {
			_ = cmd.Process.Kill()
			<-finished
		}
	}()
	// Ten seconds proved insufficient on the operator's loaded development
	// host, even though the same test passed repeatedly in isolation. Keep
	// the bound (30s) but diagnose premature child exits and capture stderr.
	exited, readyErr := waitFor2915SignedWindow(ready, finished, 30*time.Second)
	if readyErr != nil {
		if !exited {
			_ = cmd.Process.Kill()
			<-finished
		}
		childReaped = true
		t.Fatalf("signed RPC child startup: %v\nchild output:\n%s", readyErr, childOutput.String())
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if _, err := s.AcquireReconciliationFence(ctx, "during-rpc-2915", time.Minute); err == nil {
		t.Fatal("reconciler acquired authority during live RPC")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	exitErr := <-finished
	childReaped = true
	if exitErr == nil {
		t.Fatal("child did not terminate by SIGKILL")
	}
	if _, err := s.AcquireReconciliationFence(ctx, "after-kill-2915", time.Minute); err == nil {
		t.Fatal("reconciler bypassed orphaned durable RPC barrier")
	}
	var markers int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&markers); err != nil {
		t.Fatal(err)
	}
	if markers != 1 {
		t.Fatalf("durable marker lost after crash: %d", markers)
	}
	inspector := exec.Command(os.Args[0], "-test.run=^TestBroadcast2916OrphanInspectorChild$")
	inspector.Env = append(os.Environ(), "SCAVIUM_2916_CHILD=yes", "SCAVIUM_2916_DB="+path)
	if out, err := inspector.CombinedOutput(); err != nil {
		t.Fatalf("fresh process failed to preserve orphan marker: %v %s", err, out)
	}
}

// A child which fails before readiness must be reported with its original
// error, not after a blind 30-second timeout. No production path is involved.
func TestBroadcast2915SIGKILLChildStartupFailure6488_23_1(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux process test")
	}
	ready := filepath.Join(t.TempDir(), "ready")
	cmd := exec.Command(os.Args[0], "-test.run=^TestBroadcast2915SIGKILLChild$")
	cmd.Env = append(os.Environ(), "SCAVIUM_2915_CHILD=yes", "SCAVIUM_2915_FAIL_STARTUP_TEST=yes")
	var childOutput bytes.Buffer
	cmd.Stdout, cmd.Stderr = &childOutput, &childOutput
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	go func() { finished <- cmd.Wait() }()
	exited, err := waitFor2915SignedWindow(ready, finished, 5*time.Second)
	if !exited || err == nil || !strings.Contains(err.Error(), "exited before readiness") {
		if !exited {
			_ = cmd.Process.Kill()
			<-finished
		}
		t.Fatalf("expected immediate child-exit diagnosis; exited=%v err=%v output=%s", exited, err, childOutput.String())
	}
	if !strings.Contains(childOutput.String(), "injected child startup failure 6488.23.1") {
		t.Fatalf("child error not preserved: %s", childOutput.String())
	}
}

// Iter2916: a completely new executable invocation (not merely a second
// connection in the parent process) must observe the orphaned marker.
func TestBroadcast2916OrphanInspectorChild(t *testing.T) {
	if os.Getenv("SCAVIUM_2916_CHILD") != "yes" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_2916_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if _, err := s.AcquireReconciliationFence(ctx, "fresh-reconciler-2916", time.Minute); err == nil {
		t.Fatal("fresh process acquired reconciliation despite orphan RPC marker")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("orphan marker count=%d", count)
	}
}
