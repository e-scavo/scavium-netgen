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

// Iter2913-2915: separate OS processes compete for one durable authority.
// This deliberately tests actual SQLite locking rather than two goroutines
// sharing a *Store. A failed contender must not replace the live owner.
func TestFence2913MultiProcessSingleWinner(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fence.db")
	seed, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	seed.Close()
	const workers = 4
	type outcome struct {
		out string
		err error
	}
	results := make([]outcome, workers)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			cmd := exec.Command(os.Args[0], "-test.run=^TestFence2913Child$")
			cmd.Env = append(os.Environ(), "SCAVIUM_2913_CHILD=1", "SCAVIUM_2913_DB="+path, fmt.Sprintf("SCAVIUM_2913_OWNER=worker%d", i))
			data, e := cmd.CombinedOutput()
			results[i] = outcome{string(data), e}
		}(i)
	}
	close(start)
	wg.Wait()
	winners := 0
	for i, r := range results {
		if r.err != nil {
			t.Fatalf("child %d: %v: %s", i, r.err, r.out)
		}
		if strings.Contains(r.out, "ACQUIRED_2913") {
			winners++
		} else if !strings.Contains(r.out, "DENIED_2913") {
			t.Fatalf("child %d unknown result: %s", i, r.out)
		}
	}
	if winners != 1 {
		t.Fatalf("expected one winner, got %d: %+v", winners, results)
	}
	check, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer check.Close()
	var generation int64
	var owner string
	if err := check.db.QueryRow(`SELECT generation,owner FROM reconciliation_fence WHERE id=1`).Scan(&generation, &owner); err != nil {
		t.Fatal(err)
	}
	if generation != 1 || !strings.HasPrefix(owner, "worker") {
		t.Fatalf("unexpected authority generation=%d owner=%q", generation, owner)
	}
	if _, err := check.AcquireReconciliationFence(context.Background(), "late-contender", time.Minute); err == nil {
		t.Fatal("late contender replaced live owner")
	}
}

func TestFence2913Child(t *testing.T) {
	if os.Getenv("SCAVIUM_2913_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_2913_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	token, err := s.AcquireReconciliationFence(context.Background(), os.Getenv("SCAVIUM_2913_OWNER"), time.Minute)
	if err != nil {
		fmt.Println("DENIED_2913", err)
		return
	}
	if token == nil {
		t.Fatal("nil successful token")
	}
	fmt.Println("ACQUIRED_2913")
}

// Iter2914: a process which has finished and released its authority cannot
// authorize another lease generation after a different process takes over.
func TestFence2914CrossProcessReleaseAndSuccessor(t *testing.T) {
	path := filepath.Join(t.TempDir(), "successor.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	token, err := first.AcquireReconciliationFence(ctx, "first-owner", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestFence2913Child$")
	cmd.Env = append(os.Environ(), "SCAVIUM_2913_CHILD=1", "SCAVIUM_2913_DB="+path, "SCAVIUM_2913_OWNER=successor")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "ACQUIRED_2913") {
		t.Fatalf("successor failed: %v %s", err, out)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var generation int64
	var owner string
	if err := reopened.db.QueryRow(`SELECT generation,owner FROM reconciliation_fence WHERE id=1`).Scan(&generation, &owner); err != nil {
		t.Fatal(err)
	}
	if generation != token.Generation+1 || owner != "successor" {
		t.Fatalf("invalid handover: generation=%d owner=%q", generation, owner)
	}
	if _, err := reopened.RenewReconciliationFence(ctx, *token, time.Minute); err == nil {
		t.Fatal("released predecessor renewed successor lease")
	}
	if err := reopened.ReleaseReconciliationFence(ctx, *token); err == nil {
		t.Fatal("released predecessor revoked successor lease")
	}
}
