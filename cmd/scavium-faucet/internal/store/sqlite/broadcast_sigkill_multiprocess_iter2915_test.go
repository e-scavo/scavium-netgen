package sqlite

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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

func TestBroadcast2915SIGKILLRetainsDurableBarrierAcrossProcesses(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux SIGKILL and flock required")
	}
	path := filepath.Join(t.TempDir(), "rpc-killed.db")
	ready := filepath.Join(t.TempDir(), "ready")
	cmd := exec.Command(os.Args[0], "-test.run=^TestBroadcast2915SIGKILLChild$")
	cmd.Env = append(os.Environ(), "SCAVIUM_2915_CHILD=yes", "SCAVIUM_2915_DB="+path, "SCAVIUM_2915_READY="+ready)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("child did not begin signed RPC window")
		}
		time.Sleep(20 * time.Millisecond)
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
	if err := cmd.Wait(); err == nil {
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
