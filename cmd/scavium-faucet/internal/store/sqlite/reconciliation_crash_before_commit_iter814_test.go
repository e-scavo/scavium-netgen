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

// TestRecovery814CrashChild deliberately exits without committing a SQLite writer
// transaction. It is a crash-before-commit test, not an injection into the
// production resolver's commit path.
func TestRecovery814CrashChild(t *testing.T) {
	if os.Getenv("SCAVIUM_RECOVERY_814_CRASH") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_RECOVERY_814_DB"))
	if err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	claim := os.Getenv("SCAVIUM_RECOVERY_814_CLAIM")
	result, err := tx.ExecContext(context.Background(), `UPDATE requests SET status='confirmed' WHERE id=? AND status='sending'`, claim)
	if err != nil {
		t.Fatal(err)
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		t.Fatalf("expected one pending request: %d %v", n, err)
	}
	fmt.Println("RECOVERY814_UNCOMMITTED")
	os.Stdout.Sync()
	// Simulate process termination before COMMIT or ROLLBACK.
	os.Exit(74)
}

func TestRecovery814CrashBeforeCommitAndResume(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestRecovery814CrashChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_RECOVERY_814_CRASH=1", "SCAVIUM_RECOVERY_814_DB="+path, "SCAVIUM_RECOVERY_814_CLAIM="+claim)
	output, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "RECOVERY814_UNCOMMITTED") {
		t.Fatalf("crash child did not reach uncommitted state: err=%v output=%s", err, output)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("uncommitted crash changed request: %q %v", status, err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "restart-814", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	recoverCmd := exec.Command(os.Args[0], "-test.run=^TestFencedRecovery812Child$", "-test.v")
	recoverCmd.Env = append(os.Environ(), "SCAVIUM_RECOVERY_812_CHILD=1", "SCAVIUM_RECOVERY_812_DB="+path, "SCAVIUM_RECOVERY_812_CLAIM="+claim, "SCAVIUM_RECOVERY_812_GEN="+strconv.FormatInt(token.Generation, 10), "SCAVIUM_RECOVERY_812_OWNER="+token.Owner, "SCAVIUM_RECOVERY_812_EXP="+token.ExpiresAt.Format(time.RFC3339Nano))
	recovered, err := recoverCmd.CombinedOutput()
	if err != nil || !strings.Contains(string(recovered), "RECOVERY812_CONFIRMED") {
		t.Fatalf("recovery after crash failed: %v %s", err, recovered)
	}
	var proofs int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("confirmation proofs=%d err=%v", proofs, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("recovered status=%q err=%v", status, err)
	}
}
