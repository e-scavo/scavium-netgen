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

// Iter2309-2311: the production Ack transaction must remain invisible to
// independent readers at its last precommit checkpoint, survive a concurrent
// cancelled writer without committing it, and recover after SIGKILL/reopen.
func TestAck2309To2311PrecommitIsolationCancellationAndRecovery(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires SIGKILL")
	}
	path, claim := setupKilledWriter1085(t)
	setup, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err = setup.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := setup.AcquireReconciliationFence(ctx, "ack2309-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = setup.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err = setup.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err = setup.Close(); err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(t.TempDir(), "ready")
	logPath := filepath.Join(t.TempDir(), "child.log")
	logFile, err := os.Create(logPath)
	if err != nil {
		t.Fatal(err)
	}
	defer logFile.Close()
	cmd := exec.Command(os.Args[0], "-test.run=^TestAck2304CheckpointChild$")
	cmd.Env = append(os.Environ(), "SCAVIUM_ACK2304_CHILD=1", "SCAVIUM_ACK2304_DB="+path, "SCAVIUM_ACK2304_CLAIM="+claim, "SCAVIUM_ACK2304_HASH="+hash, "SCAVIUM_ACK2304_STEP=precommit", "SCAVIUM_ACK2304_READY="+ready)
	cmd.Stdout, cmd.Stderr = logFile, logFile
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	killed := false
	defer func() {
		if !killed {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	reached := false
	for deadline := time.Now().Add(12 * time.Second); time.Now().Before(deadline); {
		if b, e := os.ReadFile(ready); e == nil && string(b) == "precommit" {
			reached = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !reached {
		b, _ := os.ReadFile(logPath)
		t.Fatalf("child never reached precommit: %s", b)
	}
	reader, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	// Iter2309: a reader must observe the committed pre-Ack state, not the
	// child's private status, inserted transaction or resolved journal.
	assertPending := func(stage string) {
		t.Helper()
		var status string
		var transactions, resolved int
		if e := reader.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); e != nil {
			t.Fatal(e)
		}
		if e := reader.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&transactions); e != nil {
			t.Fatal(e)
		}
		if e := reader.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, claim).Scan(&resolved); e != nil {
			t.Fatal(e)
		}
		if status != "sending" || transactions != 0 || resolved != 0 {
			t.Fatalf("%s: uncommitted Ack leaked: status=%s tx=%d resolved=%d", stage, status, transactions, resolved)
		}
	}
	assertPending("precommit")
	// Iter2310: cancellation of an independent competing Ack must not steal
	// authority, commit the paused Ack or leave a persistent partial write.
	blockedCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	err = reader.Ack(blockedCtx, claim, domain.Transaction{Hash: common.HexToHash(hash)})
	cancel()
	if err == nil {
		t.Fatal("concurrent Ack unexpectedly committed")
	}
	assertPending("after cancelled writer")
	// Iter2311: SIGKILL followed by a fresh independent connection must permit
	// one and only one durable acknowledgement.
	if err = cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err = cmd.Wait(); err == nil {
		t.Fatal("child unexpectedly exited cleanly")
	}
	killed = true
	assertPending("after SIGKILL")
	if err = reader.Close(); err != nil {
		t.Fatal(err)
	}
	recovered, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer recovered.Close()
	if err = recovered.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err != nil {
		t.Fatalf("recovery Ack: %v", err)
	}
	assertAck2301Durable(t, recovered, claim)
	if err = recovered.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err == nil {
		t.Fatal("duplicate Ack succeeded")
	}
	assertAck2301Durable(t, recovered, claim)
}
