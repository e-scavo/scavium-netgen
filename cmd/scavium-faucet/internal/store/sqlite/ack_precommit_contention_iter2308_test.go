package sqlite

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2308: a second independent SQLite connection cannot commit the same
// signed payment while production Ack is paused immediately before commit.
// Killing the holder must leave a recoverable, unacknowledged signed attempt.
func TestAck2308PrecommitConcurrentWriterAfterSIGKILL(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires SIGKILL")
	}
	path, claim := setupKilledWriter1085(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "ack2308-successor", time.Minute)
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
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(t.TempDir(), "ready")
	cmd := exec.Command(os.Args[0], "-test.run=^TestAck2304CheckpointChild$")
	cmd.Env = append(os.Environ(), "SCAVIUM_ACK2304_CHILD=1", "SCAVIUM_ACK2304_DB="+path, "SCAVIUM_ACK2304_CLAIM="+claim, "SCAVIUM_ACK2304_HASH="+hash, "SCAVIUM_ACK2304_STEP=precommit", "SCAVIUM_ACK2304_READY="+ready)
	log, err := os.Create(filepath.Join(t.TempDir(), "child.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	cmd.Stdout, cmd.Stderr = log, log
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	reached := false
	for deadline := time.Now().Add(12 * time.Second); time.Now().Before(deadline); {
		if b, e := os.ReadFile(ready); e == nil && string(b) == "precommit" {
			reached = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !reached {
		t.Fatal("production Ack did not reach precommit checkpoint")
	}
	competing, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer competing.Close()
	attemptCtx, cancel := context.WithTimeout(ctx, 120*time.Millisecond)
	defer cancel()
	if err = competing.Ack(attemptCtx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err == nil {
		t.Fatal("competing Ack committed while first transaction held write lock")
	}
	if err = cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err = cmd.Wait(); err == nil {
		t.Fatal("child did not die")
	}
	var status string
	if err = competing.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("uncommitted Ack leaked: %s", status)
	}
	if err = competing.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err != nil {
		t.Fatalf("recovery Ack: %v", err)
	}
	assertAck2301Durable(t, competing, claim)
	if err = competing.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err == nil {
		t.Fatal("duplicate Ack succeeded")
	}
}
