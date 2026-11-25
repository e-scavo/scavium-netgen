package sqlite

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2427: a competing ACK from a separate process must not observe any
// partial state of a killed WAL writer. The child uses the real Ack path,
// unlike the synthetic uncommitted writes used by the earlier crash test.
func TestAck2427IndependentRecoveryAfterUncommittedWriterSIGKILL(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires SIGKILL")
	}
	// Iter2432: exercise the production Ack write checkpoints, including the
	// precommit boundary, rather than only synthetic SQL write fixtures.
	for _, step := range []string{"request", "transaction", "journal", "precommit", "postcommit"} {
		t.Run(step, func(t *testing.T) {
			path, claim := setupKilledWriter1085(t)
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
				t.Fatal(err)
			}
			token, err := s.AcquireReconciliationFence(ctx, "ack2427-"+step, time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseReconciliationFence(ctx, *token); err != nil {
				t.Fatal(err)
			}
			var hash string
			if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			ready := filepath.Join(t.TempDir(), "ready")
			writer := exec.Command(os.Args[0], "-test.run=^TestAck2304CheckpointChild$")
			writer.Env = append(os.Environ(), "SCAVIUM_ACK2304_CHILD=1", "SCAVIUM_ACK2304_DB="+path, "SCAVIUM_ACK2304_CLAIM="+claim, "SCAVIUM_ACK2304_HASH="+hash, "SCAVIUM_ACK2304_STEP="+step, "SCAVIUM_ACK2304_READY="+ready)
			if err = writer.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = writer.Process.Kill(); _ = writer.Wait() }()
			deadline := time.Now().Add(10 * time.Second)
			for {
				if _, err = os.Stat(ready); err == nil {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("writer never reached uncommitted checkpoint")
				}
				time.Sleep(15 * time.Millisecond)
			}
			// Iter2433: an independent reader must observe the original committed
			// snapshot even when the production Ack has reached its precommit
			// checkpoint. This proves isolation, not merely writer contention.
			observer, observerErr := Open(path)
			if observerErr != nil {
				t.Fatal(observerErr)
			}
			var observedStatus string
			var observedTransactions, observedResolved int
			observerErr = observer.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&observedStatus)
			if observerErr == nil {
				observerErr = observer.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&observedTransactions)
			}
			if observerErr == nil {
				observerErr = observer.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, claim).Scan(&observedResolved)
			}
			closeErr := observer.Close()
			if observerErr != nil {
				t.Fatalf("independent reader failed: %v", observerErr)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
			// Iter2434: after commit, the durable state must be fully visible,
			// even though the writer has not yet returned success. Before
			// commit, independent readers must see none of those writes.
			if step == "postcommit" {
				if observedStatus != "sent" || observedTransactions != 1 || observedResolved != 1 {
					t.Fatalf("committed Ack not atomically visible: status=%q tx=%d resolved=%d", observedStatus, observedTransactions, observedResolved)
				}
			} else if observedStatus != "sending" || observedTransactions != 0 || observedResolved != 0 {
				t.Fatalf("uncommitted Ack leaked to independent reader: status=%q tx=%d resolved=%d", observedStatus, observedTransactions, observedResolved)
			}
			// Independent contender must not acknowledge while the uncommitted
			// writer owns SQLite's write lock. A short timeout is an expected denial.
			contender := exec.Command(os.Args[0], "-test.run=^TestAck2427ContenderChild$")
			contender.Env = append(os.Environ(), "SCAVIUM_2427_CHILD=1", "SCAVIUM_2427_DB="+path, "SCAVIUM_2427_CLAIM="+claim, "SCAVIUM_2427_HASH="+hash)
			if step != "postcommit" {
				contender.Env = append(contender.Env, "SCAVIUM_2427_EXPECT_BLOCK=1")
			}
			if step == "postcommit" {
				contender.Env = append(contender.Env, "SCAVIUM_2428_REPLAY=1")
			}
			if out, e := contender.CombinedOutput(); e != nil {
				t.Fatalf("blocked/replayed contender: %v %s", e, out)
			}
			if err = writer.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			if err = writer.Wait(); err == nil {
				t.Fatal("writer exited without SIGKILL")
			}
			// Iter2429: distinguish a genuine forced termination from a
			// child exiting with a test failure. Otherwise this test can
			// silently claim to cover crash recovery without a crash.
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) {
				t.Fatalf("writer did not report a process exit: %v", err)
			}
			waitStatus, ok := exitErr.Sys().(syscall.WaitStatus)
			if !ok || !waitStatus.Signaled() || waitStatus.Signal() != syscall.SIGKILL {
				t.Fatalf("writer exited without SIGKILL: %v", err)
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			// A new process must recover the pending signed journal exactly once.
			contender = exec.Command(os.Args[0], "-test.run=^TestAck2427ContenderChild$")
			contender.Env = append(os.Environ(), "SCAVIUM_2427_CHILD=1", "SCAVIUM_2427_DB="+path, "SCAVIUM_2427_CLAIM="+claim, "SCAVIUM_2427_HASH="+hash)
			if step == "postcommit" {
				contender.Env = append(contender.Env, "SCAVIUM_2428_REPLAY=1")
			}
			if out, e := contender.CombinedOutput(); e != nil {
				t.Fatalf("recovery contender: %v %s", e, out)
			}
			// Iter2428: a second independent process replays the same signed
			// evidence after the first recovery commit. Rejection is permitted;
			// a second durable payout is not.
			replay := exec.Command(os.Args[0], "-test.run=^TestAck2427ContenderChild$")
			replay.Env = append(os.Environ(), "SCAVIUM_2427_CHILD=1", "SCAVIUM_2427_DB="+path, "SCAVIUM_2427_CLAIM="+claim, "SCAVIUM_2427_HASH="+hash, "SCAVIUM_2428_REPLAY=1")
			if out, e := replay.CombinedOutput(); e != nil {
				t.Fatalf("independent replay: %v %s", e, out)
			}
			// Iter2435: once the ACK has durably committed, independent
			// processes racing to replay the same signed evidence must all
			// be denied. This checks a concurrent post-commit boundary rather
			// than the sequential replay covered by Iter2428.
			if step == "postcommit" {
				const replayWorkers = 4
				var wg sync.WaitGroup
				failures := make(chan error, replayWorkers)
				for i := 0; i < replayWorkers; i++ {
					wg.Add(1)
					go func(index int) {
						defer wg.Done()
						cmd := exec.Command(os.Args[0], "-test.run=^TestAck2427ContenderChild$")
						cmd.Env = append(os.Environ(), "SCAVIUM_2427_CHILD=1", "SCAVIUM_2427_DB="+path, "SCAVIUM_2427_CLAIM="+claim, "SCAVIUM_2427_HASH="+hash, "SCAVIUM_2428_REPLAY=1")
						if output, runErr := cmd.CombinedOutput(); runErr != nil {
							failures <- fmt.Errorf("replay process %d: %w: %s", index, runErr, output)
						}
					}(i)
				}
				wg.Wait()
				close(failures)
				for failure := range failures {
					t.Error(failure)
				}
			}
			reopened, e := Open(path)
			if e != nil {
				t.Fatal(e)
			}
			defer reopened.Close()
			var count, pending int
			var status string
			if e = reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, claim).Scan(&count); e != nil {
				t.Fatal(e)
			}
			if e = reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); e != nil {
				t.Fatal(e)
			}
			if e = reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); e != nil {
				t.Fatal(e)
			}
			// Iter2436: counting rows alone is insufficient: a corrupted
			// replacement hash could still leave exactly one transaction.
			// Recovery must preserve the original signed transaction identity.
			var committedHash string
			if e = reopened.db.QueryRowContext(ctx, `SELECT tx_hash FROM transactions WHERE request_id=?`, claim).Scan(&committedHash); e != nil {
				t.Fatal(e)
			}
			if !strings.EqualFold(committedHash, hash) {
				t.Fatalf("recovery changed signed transaction hash: want=%s got=%s", hash, committedHash)
			}
			if count != 1 || pending != 0 || !strings.EqualFold(status, "sent") {
				t.Fatalf("partial/duplicate ACK: count=%d pending=%d status=%s", count, pending, status)
			}
		})
	}
}

func TestAck2427ContenderChild(t *testing.T) {
	if os.Getenv("SCAVIUM_2427_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_2427_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	timeout := 10 * time.Second
	if os.Getenv("SCAVIUM_2427_EXPECT_BLOCK") == "1" {
		timeout = 100 * time.Millisecond
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	err = s.Ack(ctx, os.Getenv("SCAVIUM_2427_CLAIM"), domain.Transaction{Hash: common.HexToHash(os.Getenv("SCAVIUM_2427_HASH"))})
	if os.Getenv("SCAVIUM_2427_EXPECT_BLOCK") == "1" {
		if err == nil {
			t.Fatal("ACK succeeded while writer transaction remained open")
		}
		// Iter2431: a malformed fixture or unrelated validation failure
		// must not masquerade as evidence that WAL locking denied ACK.
		// The contender uses a deadline; the only acceptable outcomes are
		// deadline cancellation or SQLite's locked/busy write conflict.
		msg := strings.ToLower(err.Error())
		if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) &&
			!strings.Contains(msg, "locked") && !strings.Contains(msg, "busy") {
			t.Fatalf("ACK failed for an unrelated reason, not WAL contention: %v", err)
		}
		return
	}
	if os.Getenv("SCAVIUM_2428_REPLAY") == "1" {
		// Iter2430: replay must be denied by the durable state machine.
		// Previously this helper ignored both successful and failed replay,
		// so a broken duplicate-ACK guard could go unnoticed if the second
		// insert was independently suppressed by a uniqueness constraint.
		if err == nil {
			t.Fatal("independent replay unexpectedly accepted a resolved ACK")
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
}
