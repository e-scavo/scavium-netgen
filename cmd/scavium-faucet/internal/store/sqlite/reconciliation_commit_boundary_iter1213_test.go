package sqlite

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The child terminates at one of the two observable SQLite commit boundaries.
// This is deliberately NOT a fault injection into the COMMIT syscall itself.
func TestRecovery1213CommitBoundaryChild(t *testing.T) {
	mode := os.Getenv("SCAVIUM_1213_MODE")
	if mode == "" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_1213_DB"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	claim := os.Getenv("SCAVIUM_1213_CLAIM")
	result, err := tx.ExecContext(ctx, `UPDATE requests SET status='confirmed' WHERE id=? AND status='sending'`, claim)
	if err != nil {
		t.Fatal(err)
	}
	count, err := result.RowsAffected()
	if err != nil || count != 1 {
		t.Fatalf("updated=%d err=%v", count, err)
	}
	if mode == "after" {
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		fmt.Println("SCAVIUM1213_COMMITTED")
	} else if mode == "before" {
		fmt.Println("SCAVIUM1213_UNCOMMITTED")
	} else {
		t.Fatal("unknown mode")
	}
	os.Stdout.Sync()
	os.Exit(0)
}

func TestRecovery1213CrashBeforeCommitPreservesSignedJournal(t *testing.T) {
	checkCommitBoundary1213(t, "before")
}
func TestRecovery1214ExitAfterCommitPersistsPartialTransition(t *testing.T) {
	checkCommitBoundary1213(t, "after")
}
func checkCommitBoundary1213(t *testing.T, mode string) {
	ctx := context.Background()
	s, claim := setupSendingRPC235(t)
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestRecovery1213CommitBoundaryChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_1213_MODE="+mode, "SCAVIUM_1213_DB="+path, "SCAVIUM_1213_CLAIM="+claim)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("child %s: %v %s", mode, err, output)
	}
	marker := "SCAVIUM1213_UNCOMMITTED"
	if mode == "after" {
		marker = "SCAVIUM1213_COMMITTED"
	}
	if !strings.Contains(string(output), marker) {
		t.Fatalf("child did not reach boundary: %s", output)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var status string
	if err := reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	var pending int
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if pending != 1 {
		t.Fatalf("lost signed journal: %d", pending)
	}
	if mode == "before" {
		if status != "sending" {
			t.Fatalf("uncommitted transition persisted: %s", status)
		}
		token, err := reopened.AcquireReconciliationFence(ctx, "successor-1213", time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		if err := reopened.ReleaseReconciliationFence(ctx, *token); err != nil {
			t.Fatal(err)
		}
	} else {
		// A bare request update is NOT an authorized resolver commit. This test
		// documents the danger of treating a request status as proof of payment.
		if status != "confirmed" {
			t.Fatalf("committed transition lost: %s", status)
		}
		var proofs int
		if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
			t.Fatal(err)
		}
		if proofs != 0 {
			t.Fatalf("unexpected confirmation proof: %d", proofs)
		}
	}
}

// A production resolver's successful commit must be durable as one unit after
// its worker exits: request status, canonical proof, and signed journal.
func TestRecovery1215CommittedResolverSurvivesProcessExit(t *testing.T) {
	ctx := context.Background()
	seed, claim := setupSendingRPC235(t)
	var path string
	if err := seed.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	token, err := seed.AcquireReconciliationFence(ctx, "commit-boundary-1215", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestFencedRecovery812Child$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_RECOVERY_812_CHILD=1", "SCAVIUM_RECOVERY_812_DB="+path, "SCAVIUM_RECOVERY_812_CLAIM="+claim, "SCAVIUM_RECOVERY_812_GEN="+strconv.FormatInt(token.Generation, 10), "SCAVIUM_RECOVERY_812_OWNER="+token.Owner, "SCAVIUM_RECOVERY_812_EXP="+token.ExpiresAt.Format(time.RFC3339Nano))
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "RECOVERY812_CONFIRMED") {
		t.Fatalf("resolver child: %v %s", err, output)
	}
	if err := seed.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	assertSingleConfirmation1076(t, reopened, claim)
	var pending int
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if pending != 0 {
		t.Fatalf("committed resolver left %d unresolved signed attempts", pending)
	}
}
