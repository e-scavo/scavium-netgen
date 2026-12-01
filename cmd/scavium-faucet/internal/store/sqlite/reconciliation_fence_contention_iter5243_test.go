package sqlite

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Iter5243: exercise lease contention through a real OS process, not merely
// independent connections in one process. A losing contender must not mutate
// the durable generation or inherit the current owner's authority.
func TestReconciliationFenceContention5243Child(t *testing.T) {
	mode := os.Getenv("SCAVIUM_5243_CHILD")
	if mode == "" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_5243_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	var before, after int64
	if err := s.db.QueryRowContext(ctx, `SELECT generation FROM reconciliation_fence WHERE id=1`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "contender-5243", time.Minute)
	switch mode {
	case "held":
		if err == nil || token != nil {
			t.Fatalf("contender stole held lease: token=%+v err=%v", token, err)
		}
		if !strings.Contains(err.Error(), "already held") {
			t.Fatalf("unexpected contention error: %v", err)
		}
	case "free":
		if err != nil || token == nil {
			t.Fatalf("contender could not acquire free lease: token=%+v err=%v", token, err)
		}
		if token.Generation != before+1 {
			t.Fatalf("generation did not advance: %d -> %d", before, token.Generation)
		}
		if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatalf("unexpected child mode %q", mode)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT generation FROM reconciliation_fence WHERE id=1`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if mode == "held" && after != before {
		t.Fatalf("failed contender changed generation: %d -> %d", before, after)
	}
	if mode == "free" && after != before+1 {
		t.Fatalf("released contender changed generation: %d -> %d", before, after)
	}
}

func TestReconciliationFenceContention5243AcrossProcesses(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("OS-process lease test requires POSIX environment")
	}
	s, _ := setupSendingRPC235(t)
	ctx := context.Background()
	var seq int
	var name, path string
	if err := s.db.QueryRowContext(ctx, `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	original, err := s.AcquireReconciliationFence(ctx, "original-5243", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	child := func(mode string) {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestReconciliationFenceContention5243Child$")
		cmd.Env = append(os.Environ(), "SCAVIUM_5243_CHILD="+mode, "SCAVIUM_5243_DB="+path)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("child %s: %v: %s", mode, err, strings.TrimSpace(string(out)))
		}
	}
	for i := 0; i < 3; i++ {
		t.Run(fmt.Sprintf("held-%d", i), func(t *testing.T) { child("held") })
	}
	if err := s.validateReconciliationFenceRead321(ctx, *original); err != nil {
		t.Fatalf("owner lost authority to failed contender: %v", err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *original); err != nil {
		t.Fatal(err)
	}
	child("free")
	if err := s.validateReconciliationFenceRead321(ctx, *original); err == nil {
		t.Fatal("old generation regained authority after child release")
	}
	successor, err := s.AcquireReconciliationFence(ctx, "successor-5243", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if successor.Generation != original.Generation+2 {
		t.Fatalf("generation skip: original=%d successor=%d", original.Generation, successor.Generation)
	}
	if err := s.ReleaseReconciliationFence(ctx, *successor); err != nil {
		t.Fatal(err)
	}
}

// Iter5244: a process that outlives its lease cannot release or resume it;
// the independent process must be able to claim the expired generation.
func TestReconciliationFenceExpiry5244AcrossProcesses(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("OS-process lease test requires POSIX environment")
	}
	s, _ := setupSendingRPC235(t)
	ctx := context.Background()
	var seq int
	var name, path string
	if err := s.db.QueryRowContext(ctx, `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	old, err := s.AcquireReconciliationFence(ctx, "expiring-5244", 50*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(90 * time.Millisecond)
	if err := s.validateReconciliationFenceRead321(ctx, *old); err == nil {
		t.Fatal("expired operator retained read authority")
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestReconciliationFenceContention5243Child$")
	cmd.Env = append(os.Environ(), "SCAVIUM_5243_CHILD=free", "SCAVIUM_5243_DB="+path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("independent process could not acquire expired lease: %v: %s", err, strings.TrimSpace(string(out)))
	}
	if err := s.ReleaseReconciliationFence(ctx, *old); err == nil {
		t.Fatal("expired operator released successor generation")
	}
	next, err := s.AcquireReconciliationFence(ctx, "new-5244", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if next.Generation != old.Generation+2 {
		t.Fatalf("unexpected generation after expiry handoff: %d -> %d", old.Generation, next.Generation)
	}
	if err := s.ReleaseReconciliationFence(ctx, *next); err != nil {
		t.Fatal(err)
	}
}
