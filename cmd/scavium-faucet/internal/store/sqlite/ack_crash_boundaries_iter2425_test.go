package sqlite

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2425: a subprocess exits without running deferred cleanup at two
// persistence boundaries. The parent must distinguish an uncommitted ACK
// from an ACK whose SQLite commit survived the process exit.
func TestAck2425CrashBoundaryChild(t *testing.T) {
	mode := os.Getenv("SCAVIUM_2425_CHILD")
	if mode == "" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_2425_DB"))
	if err != nil {
		t.Fatal(err)
	}
	if mode == "before" || mode == "before-sigkill" {
		if mode == "before-sigkill" {
			_ = syscall.Kill(os.Getpid(), syscall.SIGKILL)
		}
		os.Exit(0)
	}
	if mode != "after" && mode != "after-sigkill" {
		t.Fatalf("invalid child mode %q", mode)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err = s.Ack(ctx, os.Getenv("SCAVIUM_2425_CLAIM"), domain.Transaction{Hash: common.HexToHash(os.Getenv("SCAVIUM_2425_HASH"))})
	if err != nil {
		t.Fatalf("ack before crash: %v", err)
	}
	if mode == "after-sigkill" {
		_ = syscall.Kill(os.Getpid(), syscall.SIGKILL)
	}
	os.Exit(0)
}

func TestAck2425CrashBeforeAndAfterCommitConverges(t *testing.T) {
	for _, mode := range []string{"before", "after", "before-sigkill", "after-sigkill"} {
		t.Run(mode, func(t *testing.T) {
			path, claim := setupKilledWriter1085(t)
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			ctx := context.Background()
			var hash string
			if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
				t.Fatal(err)
			}
			token, err := s.AcquireReconciliationFence(ctx, "ack2425-successor", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestAck2425CrashBoundaryChild$", "-test.v")
			cmd.Env = append(os.Environ(), "SCAVIUM_2425_CHILD="+mode, "SCAVIUM_2425_DB="+path, "SCAVIUM_2425_CLAIM="+claim, "SCAVIUM_2425_HASH="+hash)
			if out, err := cmd.CombinedOutput(); err != nil {
				exit, ok := err.(*exec.ExitError)
				if !strings.HasSuffix(mode, "-sigkill") || !ok || exit.ExitCode() != -1 || exit.ProcessState.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
					t.Fatalf("child %s failed: %v: %s", mode, err, out)
				}
			} else if strings.HasSuffix(mode, "-sigkill") {
				t.Fatal("SIGKILL child unexpectedly exited normally")
			}
			// Reopen after the abrupt process exit: no in-memory state may be trusted.
			reopened, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			var count, unresolved int
			var status string
			if err := reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, claim).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if err := reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
				t.Fatal(err)
			}
			if err := reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if strings.HasPrefix(mode, "before") && (count != 0 || unresolved != 1 || !strings.EqualFold(status, "sending")) {
				t.Fatalf("before commit: count=%d unresolved=%d status=%q", count, unresolved, status)
			}
			if strings.HasPrefix(mode, "after") && (count != 1 || unresolved != 0 || !strings.EqualFold(status, "sent")) {
				t.Fatalf("after commit: count=%d unresolved=%d status=%q", count, unresolved, status)
			}
			evidence := domain.Transaction{Hash: common.HexToHash(hash)}
			if err := reopened.Ack(ctx, claim, evidence); strings.HasPrefix(mode, "before") && err != nil {
				t.Fatalf("recovery ACK: %v", err)
			}
			// A resolved signed attempt must fail closed on replay, not authorize a second mutation.
			_ = reopened.Ack(ctx, claim, evidence)
			if err := reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, claim).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if err := reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
				t.Fatal(err)
			}
			if count != 1 || unresolved != 0 {
				t.Fatalf("replay duplicated or lost payout: count=%d unresolved=%d", count, unresolved)
			}
		})
	}
}
