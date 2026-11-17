package sqlite

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestReconciliationFence795SubprocessHelper is invoked only by the parent
// through a separate test executable process, never during a normal suite run.
func TestReconciliationFence795SubprocessHelper(t *testing.T) {
	mode := os.Getenv("SCAVIUM_FENCE_795_HELPER")
	if mode == "" {
		return
	}
	path := os.Getenv("SCAVIUM_FENCE_795_DB")
	if path == "" {
		t.Fatal("missing child database path")
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if mode == "lock" {
		conn, err := s.db.Conn(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		if _, err := conn.ExecContext(context.Background(), `BEGIN IMMEDIATE`); err != nil {
			t.Fatal(err)
		}
		defer conn.ExecContext(context.Background(), `ROLLBACK`)
		fmt.Println("FENCE795_LOCKED")
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(line) != "unlock" {
			t.Fatalf("unexpected unlock command: %q", line)
		}
		if _, err := conn.ExecContext(context.Background(), `ROLLBACK`); err != nil {
			t.Fatal(err)
		}
		fmt.Println("FENCE795_UNLOCKED")
		return
	}
	ttl := 5 * time.Second
	if mode == "crash" {
		ttl = 3 * time.Second
	}
	// Iter914: allow a longer crash lease for integration assertions that
	// must observe live ownership despite subprocess scheduling delays.
	if mode == "crash-long-914" {
		ttl = 12 * time.Second
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "child-795", ttl)
	if err != nil {
		t.Fatal(err)
	}
	// Protocol: one READY line, then one command on stdin. A crash-mode child
	// exits without release to simulate loss of its owning process.
	fmt.Printf("FENCE795_READY:%d\n", token.Generation)
	if mode == "crash" || mode == "crash-long-914" {
		return
	}
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(line) != "release" {
		t.Fatalf("unexpected child command: %q", line)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
	fmt.Println("FENCE795_RELEASED")
}

func startFence795Child(t *testing.T, path, mode string) (*exec.Cmd, io.WriteCloser, *bufio.Reader) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestReconciliationFence795SubprocessHelper$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_FENCE_795_HELPER="+mode, "SCAVIUM_FENCE_795_DB="+path)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = stdin.Close()
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})
	return cmd, stdin, bufio.NewReader(stdout)
}

// readFence795MarkerWithTimeout bounds subprocess handshakes. A child blocked
// on SQLite or failing before READY must not hang the entire suite indefinitely.
// The reader belongs to one parent goroutine at a time; on timeout the caller's
// registered cleanup kills the child, unblocking the pending ReadString.
func readFence795MarkerWithTimeout(reader *bufio.Reader, marker string, timeout time.Duration) (string, error) {
	type response struct {
		value string
		err   error
	}
	done := make(chan response, 1)
	go func() {
		var output bytes.Buffer
		for i := 0; i < 12; i++ {
			line, err := reader.ReadString('\n')
			if err != nil {
				done <- response{err: fmt.Errorf("waiting for %s after %q: %w", marker, output.String(), err)}
				return
			}
			output.WriteString(line)
			if strings.HasPrefix(line, marker) {
				done <- response{value: strings.TrimSpace(strings.TrimPrefix(line, marker))}
				return
			}
		}
		done <- response{err: fmt.Errorf("child did not emit %s in %q", marker, output.String())}
	}()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case result := <-done:
		return result.value, result.err
	case <-timer.C:
		return "", fmt.Errorf("timed out after %s waiting for child marker %s", timeout, marker)
	}
}

func readFence795Marker(t *testing.T, reader *bufio.Reader, marker string) string {
	t.Helper()
	value, err := readFence795MarkerWithTimeout(reader, marker, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func fence795Path(t *testing.T) string {
	t.Helper()
	s := openTempStore(t)
	defer s.Close()
	var seq int
	var name, path string
	if err := s.db.QueryRowContext(context.Background(), `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	return path
}

// Two separate OS processes must observe the same exclusive lease and its
// monotonically increasing generation. Releasing the old token is forbidden.
func TestReconciliationFence795CrossProcessOwnership(t *testing.T) {
	path := fence795Path(t)
	child, input, output := startFence795Child(t, path, "release")
	generationText := readFence795Marker(t, output, "FENCE795_READY:")
	generation, err := strconv.ParseInt(generationText, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	parent, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if token, err := parent.AcquireReconciliationFence(ctx, "parent-795", 5*time.Second); err == nil || token != nil {
		t.Fatalf("parent acquired child-owned live lease: token=%+v err=%v", token, err)
	}
	if _, err := io.WriteString(input, "release\n"); err != nil {
		t.Fatal(err)
	}
	readFence795Marker(t, output, "FENCE795_RELEASED")
	if err := child.Wait(); err != nil {
		t.Fatal(err)
	}
	next, err := parent.AcquireReconciliationFence(context.Background(), "parent-795", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if next.Generation <= generation {
		t.Fatalf("generation did not advance: child=%d parent=%d", generation, next.Generation)
	}
	stale := ReconciliationFence{Generation: generation, Owner: "child-795"}
	if err := parent.ReleaseReconciliationFence(context.Background(), stale); err == nil {
		t.Fatal("stale child token released successor")
	}
	if err := parent.ReleaseReconciliationFence(context.Background(), *next); err != nil {
		t.Fatal(err)
	}
}

// A process disappearing without cleanup must not silently free the lease.
// The next owner can acquire only after expiry, with a newer generation.
func TestReconciliationFence795CrashExpiryTakeover(t *testing.T) {
	path := fence795Path(t)
	child, _, output := startFence795Child(t, path, "crash")
	generationText := readFence795Marker(t, output, "FENCE795_READY:")
	generation, err := strconv.ParseInt(generationText, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(); err != nil {
		t.Fatal(err)
	}
	parent, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	if token, err := parent.AcquireReconciliationFence(context.Background(), "takeover-795", 10*time.Second); err == nil || token != nil {
		t.Fatalf("unexpected early takeover: token=%+v err=%v", token, err)
	}
	// Wait for the recorded expiry, not an assumed scheduling duration. Under
	// -race or a loaded CI host, the child may spend appreciable time opening
	// SQLite before it acquires the lease. Poll with a bounded deadline and
	// reject unexpected errors instead of masking corrupt storage.
	deadline := time.Now().Add(10 * time.Second)
	var token *ReconciliationFence
	for {
		token, err = parent.AcquireReconciliationFence(context.Background(), "takeover-795", 10*time.Second)
		if err == nil {
			break
		}
		if err.Error() != "reconciliation fence already held" {
			t.Fatalf("unexpected takeover error: %v", err)
		}
		if time.Now().After(deadline) {
			t.Fatalf("expired child lease did not become acquirable: %v", err)
		}
		time.Sleep(25 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	if token.Generation <= generation {
		t.Fatalf("generation not advanced after crash: %d <= %d", token.Generation, generation)
	}
	if err := parent.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}

// A separate process holds a real SQLite writer lock while this process
// attempts a bounded heartbeat renewal. The retry must not outlive its
// context, and the original token must remain valid once the lock is gone.
func TestReconciliationFence795CrossProcessWriterContention(t *testing.T) {
	path := fence795Path(t)
	parent, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	token, err := parent.AcquireReconciliationFence(context.Background(), "parent-lock-795", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	child, input, output := startFence795Child(t, path, "lock")
	readFence795Marker(t, output, "FENCE795_LOCKED")
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	renewResult := make(chan error, 1)
	go func() {
		renewResult <- retryBusyFenceRenewal790(ctx, func() error {
			_, e := parent.RenewReconciliationFence(ctx, *token, 5*time.Second)
			return e
		})
	}()
	// Even drivers that honor busy_timeout only after the competing writer
	// unlocks must not deadlock the fixture or outlive the original lease.
	<-ctx.Done()
	if _, err := io.WriteString(input, "unlock\n"); err != nil {
		t.Fatal(err)
	}
	select {
	case err = <-renewResult:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("cross-process writer lock should expire heartbeat deadline, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("renewal failed to return after releasing writer lock")
	}
	readFence795Marker(t, output, "FENCE795_UNLOCKED")
	if err := child.Wait(); err != nil {
		t.Fatal(err)
	}
	if err := parent.validateReconciliationFenceRead321(context.Background(), *token); err != nil {
		t.Fatalf("lock contention unexpectedly lost fence: %v", err)
	}
	if err := parent.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}

// A renewal racing a cross-process writer cannot resurrect a lease after its
// original expiry. An error is required regardless of whether SQLite reports
// BUSY/SNAPSHOT or the explicit pre-commit expiry guard rejects the renewal.
func TestReconciliationFence795NoLateRenewalAfterProcessLock(t *testing.T) {
	path := fence795Path(t)
	parent, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	token, err := parent.AcquireReconciliationFence(context.Background(), "late-795", 350*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	child, input, output := startFence795Child(t, path, "lock")
	readFence795Marker(t, output, "FENCE795_LOCKED")
	// Ensure expiry has elapsed while the competing process holds its lock.
	time.Sleep(400 * time.Millisecond)
	if _, err := io.WriteString(input, "unlock\n"); err != nil {
		t.Fatal(err)
	}
	readFence795Marker(t, output, "FENCE795_UNLOCKED")
	if err := child.Wait(); err != nil {
		t.Fatal(err)
	}
	if renewed, err := parent.RenewReconciliationFence(context.Background(), *token, 5*time.Second); err == nil || renewed != nil {
		t.Fatalf("expired token renewed after process lock: renewed=%+v err=%v", renewed, err)
	}
	successor, err := parent.AcquireReconciliationFence(context.Background(), "successor-795", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if successor.Generation <= token.Generation {
		t.Fatalf("generation not advanced: %d <= %d", successor.Generation, token.Generation)
	}
	if err := parent.ReleaseReconciliationFence(context.Background(), *successor); err != nil {
		t.Fatal(err)
	}
}
