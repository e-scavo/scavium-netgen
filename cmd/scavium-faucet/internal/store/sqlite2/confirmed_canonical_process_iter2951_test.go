package sqlite

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCanonicalLease2951Child(t *testing.T) {
	if os.Getenv("SCAVIUM_CANONICAL_2951_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_CANONICAL_2951_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.acquireCanonicalAuditLease2948(context.Background()); err != nil {
		t.Fatal(err)
	}
	println("CANONICAL_2951_LEASE_READY")
	// Parent terminates this process with SIGKILL to simulate abrupt death.
	select {}
}

func TestCanonicalLease2951IndependentProcessSIGKILL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "canonical-lease.sqlite")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestCanonicalLease2951Child$", "-test.timeout=20s")
	cmd.Env = append(os.Environ(), "SCAVIUM_CANONICAL_2951_CHILD=1", "SCAVIUM_CANONICAL_2951_DB="+path)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	ready := make(chan bool, 1)
	go func() {
		scan := bufio.NewScanner(stderr)
		for scan.Scan() {
			if strings.Contains(scan.Text(), "CANONICAL_2951_LEASE_READY") {
				ready <- true
				return
			}
		}
		ready <- false
	}()
	select {
	case ok := <-ready:
		if !ok {
			t.Fatal("child did not acquire lease")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("child startup timeout")
	}
	if _, err := s.acquireCanonicalAuditLease2948(context.Background()); err != ErrCanonicalAuditBusy2948 {
		t.Fatalf("independent process did not exclude parent: %v", err)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("expected killed child")
	}
	// Crash leaves a durable lease, unlike an OS-only mutex. A simulated
	// expiry permits takeover while retaining owner fencing on writes.
	if _, err := s.acquireCanonicalAuditLease2948(context.Background()); err != ErrCanonicalAuditBusy2948 {
		t.Fatalf("crashed owner lost durable lease: %v", err)
	}
	if _, err := s.db.ExecContext(context.Background(), `UPDATE canonical_audit_lease_2948 SET expires_unix=0`); err != nil {
		t.Fatal(err)
	}
	owner, err := s.acquireCanonicalAuditLease2948(context.Background())
	if err != nil {
		t.Fatalf("crash recovery: %v", err)
	}
	if err := s.releaseCanonicalAuditLease2948(owner); err != nil {
		t.Fatal(err)
	}
}
