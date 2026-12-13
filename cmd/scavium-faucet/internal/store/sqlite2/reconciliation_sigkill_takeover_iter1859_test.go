package sqlite

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Iter1859: a killed process cannot revoke or renew a successor's durable
// fencing generation, even when the successor uses a fresh SQLite connection.
func TestIter1859SIGKILLLeaseOwnerChild(t *testing.T) {
	if os.Getenv("SCAVIUM_1859_CHILD") != "yes" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_1859_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	token, err := s.AcquireReconciliationFence(context.Background(), "killed-owner-1859", 900*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(token)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("SCAVIUM_1859_READY"), payload, 0600); err != nil {
		t.Fatal(err)
	}
	for {
		time.Sleep(time.Second)
	}
}

func TestIter1859SIGKILLTakeoverRejectsOldGeneration(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires SIGKILL")
	}
	path := filepath.Join(t.TempDir(), "lease.db")
	initial, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := initial.Close(); err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(t.TempDir(), "token.json")
	cmd := exec.Command(os.Args[0], "-test.run=^TestIter1859SIGKILLLeaseOwnerChild$")
	cmd.Env = append(os.Environ(), "SCAVIUM_1859_CHILD=yes", "SCAVIUM_1859_DB="+path, "SCAVIUM_1859_READY="+ready)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	var old ReconciliationFence
	deadline := time.Now().Add(8 * time.Second)
	for {
		b, e := os.ReadFile(ready)
		if e == nil {
			if e = json.Unmarshal(b, &old); e != nil {
				t.Fatal(e)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("child did not acquire lease")
		}
		time.Sleep(10 * time.Millisecond)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.AcquireReconciliationFence(context.Background(), "early-1859", time.Second); err == nil {
		t.Fatal("stole live lease")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("child not killed")
	}
	if _, err := s.AcquireReconciliationFence(context.Background(), "after-kill-1859", time.Second); err == nil {
		t.Fatal("SIGKILL unexpectedly released lease")
	}
	time.Sleep(1050 * time.Millisecond)
	next, err := s.AcquireReconciliationFence(context.Background(), "successor-1859", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if next.Generation != old.Generation+1 {
		t.Fatalf("generation: old=%d new=%d", old.Generation, next.Generation)
	}
	if _, err := s.RenewReconciliationFence(context.Background(), old, time.Second); err == nil {
		t.Fatal("stale renewal succeeded")
	}
	if err := s.ReleaseReconciliationFence(context.Background(), old); err == nil {
		t.Fatal("stale release succeeded")
	}
	if err := s.validateReconciliationFenceRead321(context.Background(), old); err == nil {
		t.Fatal("stale read validated")
	}
	if err := s.validateReconciliationFenceRead321(context.Background(), *next); err != nil {
		t.Fatalf("successor lost lease: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *next); err != nil {
		t.Fatal(err)
	}
}
