package sqlite

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Iter2712 verifies kernel lock release on actual process death, not a
// simulated Store.Close. The durable SQLite marker must survive SIGKILL.
func TestBroadcast2712SIGKILLChild(t *testing.T) {
	if os.Getenv("SCAVIUM_2712_CHILD") != "1" {
		return
	}
	path := os.Getenv("SCAVIUM_2712_DB")
	ready := os.Getenv("SCAVIUM_2712_READY")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 2712)
	ctx := context.Background()
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "kill-2712", sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "kill-2712", hash, raw, 2712, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, "kill-2712", hash); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(ready, []byte("ready"), 0600); err != nil {
		t.Fatal(err)
	}
	for {
		time.Sleep(time.Hour)
	}
}

func TestBroadcast2712SIGKILLRetainsMarkerAndReleasesKernelLock(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux SIGKILL/flock semantics required")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "kill.db")
	// Preparing the empty schema is not the process-death behavior under
	// test; keep the actual signed marker and kernel lock in the child.
	if _, err := cloneDurableTestSchema6568_1(dir, filepath.Base(path)); err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(dir, "ready")
	cmd := exec.Command(os.Args[0], "-test.run=^TestBroadcast2712SIGKILLChild$")
	cmd.Env = append(os.Environ(), "SCAVIUM_2712_CHILD=1", "SCAVIUM_2712_DB="+path, "SCAVIUM_2712_READY="+ready)
	var childOutput bytes.Buffer
	cmd.Stdout, cmd.Stderr = &childOutput, &childOutput
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	go func() { finished <- cmd.Wait() }()
	childReaped := false
	defer func() {
		if !childReaped {
			_ = cmd.Process.Kill()
			<-finished
		}
	}()
	exited, readyErr := waitFor2915SignedWindow(ready, finished, 30*time.Second)
	if readyErr != nil {
		if !exited {
			_ = cmd.Process.Kill()
			<-finished
		}
		childReaped = true
		t.Fatalf("kernel lock readiness: %v\\nchild output:\\n%s", readyErr, childOutput.String())
	}
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	ctx := context.Background()
	if _, err := other.AcquireReconciliationFence(ctx, "kill-2712", time.Minute); err == nil {
		t.Fatal("live child allowed reconciliation")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	waitErr := <-finished
	childReaped = true
	if waitErr == nil {
		t.Fatal("expected killed child")
	}
	var count int
	if err := other.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight WHERE claim_id='kill-2712'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("durable marker count=%d err=%v", count, err)
	}
	// A dead process releases flock, but never clears durable evidence.
	lock, err := other.broadcastLockFile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	unlockBroadcastFile(lock)
	if _, err := other.AcquireReconciliationFence(ctx, "kill-2712", time.Minute); err == nil {
		t.Fatal("orphan marker allowed unverified reconciliation")
	} else if errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
