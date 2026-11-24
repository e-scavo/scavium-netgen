package sqlite

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Iter2334-2336: exercise a live OS-process owner, a competing process, and
// takeover after an actual SIGKILL. RPC remains a deterministic fixture.
func TestRecovery2334ProcessLeaseChild(t *testing.T) {
	mode := os.Getenv("SCAVIUM_2334_CHILD")
	if mode == "" {
		return
	}
	ctx := context.Background()
	s, err := Open(os.Getenv("SCAVIUM_2334_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	fence, err := s.AcquireReconciliationFence(ctx, "owner-"+mode, time.Minute)
	if mode == "competitor" {
		if err == nil {
			t.Fatalf("competing process acquired live fence: %+v", fence)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if mode == "holder" {
		if err := os.WriteFile(os.Getenv("SCAVIUM_2334_READY"), []byte("held"), 0600); err != nil {
			t.Fatal(err)
		}
		// Parent terminates this process with SIGKILL; no voluntary release.
		for {
			time.Sleep(time.Second)
		}
	}
	if mode == "successor" {
		claim := os.Getenv("SCAVIUM_2334_CLAIM")
		rpc, err := recovery815RPC(s, claim)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence); err != nil {
			t.Fatal(err)
		}
		if rpc.sends != 0 {
			t.Fatalf("unexpected rebroadcast: %d", rpc.sends)
		}
		assertSingleConfirmation1076(t, s, claim)
	}
}

func TestRecovery2334To2336ProcessSIGKILLTakeover(t *testing.T) {
	if os.Getenv("SCAVIUM_2334_CHILD") != "" {
		return
	}
	s, claim := setupSendingRPC235(t)
	ctx := context.Background()
	var dbpath string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&dbpath); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(t.TempDir(), "ready")
	run := func(mode string) *exec.Cmd {
		cmd := exec.Command(os.Args[0], "-test.run=^TestRecovery2334ProcessLeaseChild$", "-test.v")
		cmd.Env = append(os.Environ(), "SCAVIUM_2334_CHILD="+mode, "SCAVIUM_2334_DB="+dbpath, "SCAVIUM_2334_CLAIM="+claim, "SCAVIUM_2334_READY="+ready)
		return cmd
	}
	holder := run("holder")
	if err := holder.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if holder.ProcessState == nil {
			holder.Process.Kill()
			holder.Wait()
		}
	}()
	deadline := time.Now().Add(8 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("holder did not acquire fence")
		}
		time.Sleep(10 * time.Millisecond)
	}
	// 2334: separate process cannot acquire the live lease.
	competitor := run("competitor")
	output, err := competitor.CombinedOutput()
	if err != nil {
		t.Fatalf("live competitor: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "PASS") {
		t.Fatalf("competitor did not finish: %s", output)
	}
	// 2335: abrupt owner death does not release the durable fence or payout.
	if err := holder.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := holder.Wait(); err == nil {
		t.Fatal("holder unexpectedly exited successfully")
	}
	reopened, err := Open(dbpath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	assertPendingWithoutProof320(t, reopened, claim)
	competitor = run("competitor")
	output, err = competitor.CombinedOutput()
	if err != nil {
		t.Fatalf("dead-owner fence: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "PASS") {
		t.Fatalf("dead-owner competitor did not finish: %s", output)
	}
	// 2336: simulate the passage of the lease expiry without sleeping a minute.
	// Only expiry is changed, retaining generation/owner as durable authority.
	if _, err := reopened.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at='2000-01-01T00:00:00Z' WHERE id=1 AND owner='owner-holder'`); err != nil {
		t.Fatal(err)
	}
	successor := run("successor")
	output, err = successor.CombinedOutput()
	if err != nil {
		t.Fatalf("successor: %v\n%s", err, output)
	}
	assertSingleConfirmation1076(t, reopened, claim)
	// A later process cannot turn the committed receipt into a second payout.
	duplicate := run("successor")
	output, err = duplicate.CombinedOutput()
	if err == nil {
		t.Fatalf("duplicate successor unexpectedly succeeded: %s", output)
	}
	assertSingleConfirmation1076(t, reopened, claim)
}
